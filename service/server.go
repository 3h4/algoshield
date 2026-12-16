package service

import (
	"bufio"
	"cmp"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"extrablocker/apps"
	"extrablocker/core"
)

// Enforcer makes a policy take effect on this computer.
type Enforcer interface {
	Apply(p core.Policy) (output string, err error)
	Status() Status
}

// Optional parts of an enforcer.
type (
	starter interface{ Start(p core.Policy) }
	ticker  interface{ Tick(p core.Policy) }
	stopper interface{ Stop() }
)

type Server struct {
	Paths    Paths
	Enforcer Enforcer
	Trusted  func(string) bool // who may have written the unlock file
	mu       sync.Mutex
	policy   core.Policy
}

func NewServer(p Paths, e Enforcer) *Server {
	s := &Server{Paths: p, Enforcer: e, Trusted: Trusted}
	s.policy = s.loadStored()
	return s
}

func (s *Server) loadStored() core.Policy {
	data, err := os.ReadFile(s.Paths.Policy)
	if err != nil {
		return core.Policy{Version: 1, Lists: []core.List{}}
	}
	var p core.Policy
	if err := json.Unmarshal(data, &p); err != nil {
		log.Printf("stored policy is unreadable (%v); serving an empty policy until it is fixed", err)
		return core.Policy{Version: 1, Lists: []core.List{}}
	}
	p.Normalize()
	return p
}

func (s *Server) Handle(req Request) Response {
	s.mu.Lock()
	defer s.mu.Unlock()
	switch req.Op {
	case "policy":
		p := s.policy
		return Response{OK: true, Policy: &p}
	case "status":
		st := s.Enforcer.Status()
		r := Response{OK: true, Status: &st}
		s.addUnlock(&r)
		return r
	case "unlockStatus":
		r := Response{OK: true}
		s.addUnlock(&r)
		return r
	case "lock":
		// Locking only makes things stricter, so anyone may do it.
		if err := ClearUnlock(s.Paths); err != nil {
			return Response{Error: err.Error()}
		}
		return Response{OK: true}
	case "apply":
		if req.Policy == nil {
			return Response{Error: "apply needs a policy"}
		}
		return s.apply(*req.Policy)
	}
	return Response{Error: "unknown request " + req.Op}
}

func (s *Server) addUnlock(r *Response) {
	if until, ok := ReadUnlock(s.Paths, s.Trusted); ok {
		r.Unlocked = true
		r.UnlockedUntil = &until
	}
}

func (s *Server) apply(next core.Policy) Response {
	next.Normalize()
	if problems := core.Validate(next); len(problems) > 0 {
		return Response{Error: problems[0]}
	}
	total := 0
	for _, l := range next.Lists {
		total += len(l.Blocks) + len(l.Exceptions)
	}
	if len(next.Lists) > 200 || total > 50000 {
		return Response{Error: "the policy is too big"}
	}
	reasons := core.ReasonsRequiringUnlock(s.policy, next)
	if len(reasons) > 0 {
		if _, ok := ReadUnlock(s.Paths, s.Trusted); !ok {
			log.Printf("refused a change that needs the padlock: %s", strings.Join(reasons, "; "))
			return Response{Error: "locked", Reasons: reasons}
		}
	}
	old, _ := os.ReadFile(s.Paths.Policy)
	data, _ := json.MarshalIndent(next, "", "  ")
	if err := writeFile(s.Paths.Policy, data); err != nil {
		return Response{Error: "could not save the policy: " + err.Error()}
	}
	out, err := s.Enforcer.Apply(next)
	if err != nil {
		if old != nil {
			_ = writeFile(s.Paths.Policy, old)
		} else {
			_ = os.Remove(s.Paths.Policy)
		}
		log.Printf("enforcing failed, kept the previous policy: %v", err)
		return Response{Error: "Extra Blocker could not apply the change. Nothing was changed.", Output: out}
	}
	s.policy = next
	if len(reasons) > 0 {
		log.Printf("applied while unlocked: %s", strings.Join(reasons, "; "))
	} else {
		log.Printf("applied a stricter change")
	}
	p := next
	return Response{OK: true, Policy: &p, Output: out}
}

func writeFile(path string, data []byte) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	tmp := fmt.Sprintf("%s.tmp-%d", path, os.Getpid())
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// Serve answers one JSON line per connection until the listener closes.
func (s *Server) Serve(ln net.Listener) error {
	for {
		conn, err := ln.Accept()
		if err != nil {
			if errors.Is(err, net.ErrClosed) {
				return nil
			}
			continue
		}
		go s.serveConn(conn)
	}
}

func (s *Server) serveConn(conn net.Conn) {
	defer conn.Close()
	_ = conn.SetDeadline(time.Now().Add(240 * time.Second))
	reader := bufio.NewReaderSize(conn, 1<<20)
	line, err := reader.ReadBytes('\n')
	var resp Response
	var req Request
	switch {
	case err != nil && len(line) == 0:
		return
	case len(line) > 8<<20:
		resp = Response{Error: "request too large"}
	case json.Unmarshal(line, &req) != nil:
		resp = Response{Error: "malformed request"}
	default:
		resp = s.Handle(req)
	}
	data, _ := json.Marshal(resp)
	_, _ = conn.Write(append(data, '\n'))
}

// Listen opens the socket. Every local user may connect; the protocol decides.
func Listen(path string) (net.Listener, error) {
	_ = os.Remove(path)
	ln, err := net.Listen("unix", path)
	if err != nil {
		return nil, err
	}
	if err := openSocket(path); err != nil {
		log.Printf("could not open the socket to every user: %v", err)
	}
	return ln, nil
}

// Enforcers

// ControllerBridge hands the policy to the Python controller (macOS, for now).
type ControllerBridge struct {
	Paths Paths
	Apps  *apps.Closer // closes the running apps of the active lists
}

func (c ControllerBridge) Apply(p core.Policy) (string, error) {
	if err := writeFile(c.Paths.Export, core.ExportColdTurkey(p)); err != nil {
		return "", err
	}
	// The controller's import is transactional: on failure it restores its own state.
	out, err := run(c.Paths.Program, 180*time.Second, "import", "--source", c.Paths.Export)
	if err != nil {
		return out, fmt.Errorf("extra-block import: %w", err)
	}
	SyncSanta(c.Paths, p)
	return out, nil
}

func (c ControllerBridge) Status() Status {
	out, _ := run(c.Paths.Program, 30*time.Second, "status")
	value := func(key string) string {
		for _, line := range strings.Split(out, "\n") {
			if strings.HasPrefix(line, key) {
				return strings.TrimSpace(strings.TrimPrefix(line, key))
			}
		}
		return ""
	}
	return Status{
		ResolverAnswering: value("Local resolver answering:") == "yes",
		ServicesLine:      cmp.Or(value("Network service(s) resolving through ExtraBlocker:"), "unknown"),
		RulesInSync:       value("Generated rules in sync:") == "yes",
		Raw:               out,
	}
}

// NoEnforcer only stores the policy. Used where no resolver exists yet.
type NoEnforcer struct{}

func (NoEnforcer) Apply(core.Policy) (string, error) { return "", nil }
func (NoEnforcer) Status() Status {
	return Status{ServicesLine: "no resolver on this system yet"}
}

func run(program string, timeout time.Duration, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, program, args...)
	cmd.Env = []string{"PATH=/usr/bin:/bin:/usr/sbin:/sbin", "LANG=C", "LC_ALL=C"}
	cmd.WaitDelay = time.Second
	out, err := cmd.CombinedOutput()
	if ctx.Err() != nil {
		return "", fmt.Errorf("%s timed out", program)
	}
	return string(out), err
}

// Policy is the policy in force.
func (s *Server) Policy() core.Policy {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.policy.Clone()
}

// Start starts the enforcer with the stored policy.
func (s *Server) Start() {
	if st, ok := s.Enforcer.(starter); ok {
		st.Start(s.Policy())
	}
}

// Tick runs once a minute: schedules switch, new network services appear, Santa's
// rules follow the active lists.
func (s *Server) Tick() {
	if t, ok := s.Enforcer.(ticker); ok {
		t.Tick(s.Policy())
	}
}

// Stop stops the enforcer. The Go engine gives the system its DNS back.
func (s *Server) Stop() {
	if st, ok := s.Enforcer.(stopper); ok {
		st.Stop()
	}
}

// Tick keeps Santa's rules in step with the active lists.
func (c ControllerBridge) Tick(p core.Policy) {
	SyncSanta(c.Paths, p)
	closeApps(c.Apps, p)
}

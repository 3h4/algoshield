package service

import (
	"bufio"
	"encoding/json"
	"errors"
	"net"
	"os"
	"path/filepath"
	"testing"
	"time"

	"extrablocker/core"
)

type fakeEnforcer struct {
	applied []core.Policy
	fail    bool
}

func (f *fakeEnforcer) Apply(p core.Policy) (string, error) {
	if f.fail {
		return "boom", errors.New("controller failed")
	}
	f.applied = append(f.applied, p)
	return "ok", nil
}
func (f *fakeEnforcer) Status() Status {
	return Status{ResolverAnswering: true, ServicesLine: "8 of 8"}
}

func testServer(t *testing.T) (*Server, *fakeEnforcer, Paths) {
	t.Helper()
	dir := t.TempDir()
	p := Paths{Dir: dir, Policy: filepath.Join(dir, "policy.json"), Export: filepath.Join(dir, "export.ctbbl"),
		Unlock: filepath.Join(dir, "unlocked-until"), Santa: filepath.Join(dir, "santa.json")}
	base := core.EnsureDNSList(core.Policy{Version: 1, Lists: []core.List{core.NewList("list-1", "Distractions", "#D23A2A")}})
	base.Lists[0].Blocks = []string{"youtube.com"}
	data, _ := json.Marshal(base)
	if err := os.WriteFile(p.Policy, data, 0o644); err != nil {
		t.Fatal(err)
	}
	f := &fakeEnforcer{}
	s := NewServer(p, f)
	s.Trusted = func(string) bool { return true } // tests do not run as root
	return s, f, p
}

func edit(t *testing.T, s *Server, change func(p *core.Policy)) Response {
	t.Helper()
	p := s.Handle(Request{Op: "policy"}).Policy.Clone()
	change(&p)
	return s.Handle(Request{Op: "apply", Policy: &p})
}

func TestPadlockIsEnforcedByTheService(t *testing.T) {
	s, f, p := testServer(t)
	if r := edit(t, s, func(p *core.Policy) { p.Lists[0].Blocks = append(p.Lists[0].Blocks, "reddit.com") }); !r.OK {
		t.Fatalf("a stricter change is free: %+v", r)
	}
	if len(f.applied) != 1 {
		t.Fatal("the enforcer must run")
	}
	r := edit(t, s, func(p *core.Policy) { p.Lists[0].Blocks = nil })
	if r.OK || len(r.Reasons) == 0 {
		t.Fatalf("removing without the padlock must be refused: %+v", r)
	}
	if _, err := WriteUnlock(p, 5*time.Minute); err != nil {
		t.Fatal(err)
	}
	if r := s.Handle(Request{Op: "unlockStatus"}); !r.Unlocked {
		t.Error("unlock status")
	}
	if r := edit(t, s, func(p *core.Policy) { p.Lists[0].Blocks = nil }); !r.OK {
		t.Fatalf("removing while unlocked: %+v", r)
	}
	if r := s.Handle(Request{Op: "lock"}); !r.OK {
		t.Fatal("anyone may lock")
	}
	if r := edit(t, s, func(p *core.Policy) { p.Lists[0].Exceptions = []string{"sverigesradio.se"} }); r.OK {
		t.Error("locked again: an exception needs the padlock")
	}
}

func TestUntrustedOrStaleUnlockIsIgnored(t *testing.T) {
	s, _, p := testServer(t)
	if _, err := WriteUnlock(p, 5*time.Minute); err != nil {
		t.Fatal(err)
	}
	s.Trusted = func(string) bool { return false }
	if r := edit(t, s, func(p *core.Policy) { p.Lists[0].Blocks = nil }); r.OK {
		t.Error("an unlock file someone else could have written must not count")
	}
	s.Trusted = func(string) bool { return true }
	data, _ := json.Marshal(unlockFile{Until: time.Now().Add(48 * time.Hour)})
	_ = os.WriteFile(p.Unlock, data, 0o644)
	if r := edit(t, s, func(p *core.Policy) { p.Lists[0].Blocks = nil }); r.OK {
		t.Error("an unlock far beyond 15 minutes must not be believed")
	}
	data, _ = json.Marshal(unlockFile{Until: time.Now().Add(-time.Minute)})
	_ = os.WriteFile(p.Unlock, data, 0o644)
	if r := edit(t, s, func(p *core.Policy) { p.Lists[0].Blocks = nil }); r.OK {
		t.Error("an expired unlock must not count")
	}
}

func TestInvalidPoliciesAndFailedEnforcement(t *testing.T) {
	s, f, p := testServer(t)
	if r := edit(t, s, func(p *core.Policy) { p.Lists[0].Blocks = append(p.Lists[0].Blocks, "apple.com") }); r.OK {
		t.Error("a protected domain must be refused")
	}
	before, _ := os.ReadFile(p.Policy)
	f.fail = true
	if r := edit(t, s, func(p *core.Policy) { p.Lists[0].Blocks = append(p.Lists[0].Blocks, "twitch.tv") }); r.OK {
		t.Error("a failed enforcement must be reported")
	}
	after, _ := os.ReadFile(p.Policy)
	if string(before) != string(after) {
		t.Error("a failed enforcement must keep the previous policy file")
	}
	if contains(s.Handle(Request{Op: "policy"}).Policy.Lists[0].Blocks, "twitch.tv") {
		t.Error("a failed enforcement must keep the previous policy in memory")
	}
}

func TestTrustedNeedsRoot(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "unlocked-until")
	_ = os.WriteFile(path, []byte("{}"), 0o644)
	if os.Geteuid() != 0 && Trusted(path) {
		t.Error("a file the daily account wrote must never be trusted")
	}
}

func TestSocketRoundTrip(t *testing.T) {
	s, _, _ := testServer(t)
	dir, err := os.MkdirTemp("/tmp", "ebsock")
	if err != nil {
		t.Skip(err)
	}
	defer os.RemoveAll(dir)
	ln, err := Listen(filepath.Join(dir, "s.sock"))
	if err != nil {
		t.Skip(err)
	}
	defer ln.Close()
	go s.Serve(ln)
	conn, err := net.Dial("unix", filepath.Join(dir, "s.sock"))
	if err != nil {
		t.Fatal(err)
	}
	defer conn.Close()
	_, _ = conn.Write([]byte(`{"op":"policy"}` + "\n"))
	line, err := bufio.NewReader(conn).ReadBytes('\n')
	if err != nil {
		t.Fatal(err)
	}
	var r Response
	if json.Unmarshal(line, &r) != nil || !r.OK || r.Policy == nil || len(r.Policy.Lists) != 2 {
		t.Fatalf("socket answer: %s", line)
	}
}

func contains(list []string, s string) bool {
	for _, x := range list {
		if x == s {
			return true
		}
	}
	return false
}

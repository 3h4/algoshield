package service

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"slices"
	"strings"
	"sync"
	"time"

	"extrablocker/apps"
	"extrablocker/core"
	"extrablocker/resolver"
	"extrablocker/sysdns"
)

// Config is config.json in the service folder.
type Config struct {
	// Engine is "go" (ExtraBlocker's own resolver) or "controller" (the Python
	// controller, macOS only). Empty picks: the controller when it is installed on a
	// Mac, otherwise go.
	Engine   string          `json:"engine,omitempty"`
	Resolver resolver.Config `json:"resolver"`
}

func DefaultConfig() Config { return Config{Resolver: resolver.DefaultConfig()} }

// LoadConfig reads config.json. A missing file gives the defaults, a broken one an
// error (the service must not guess how it was meant to run).
func LoadConfig(path string) (Config, error) {
	c := DefaultConfig()
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return c, nil
	}
	if err != nil {
		return c, err
	}
	if err := json.Unmarshal(data, &c); err != nil {
		return c, fmt.Errorf("%s: %w", path, err)
	}
	d := resolver.DefaultConfig()
	if len(c.Resolver.Listen) == 0 {
		c.Resolver.Listen = d.Listen
	}
	if len(c.Resolver.Upstreams) == 0 {
		c.Resolver.Upstreams = d.Upstreams
	}
	if c.Resolver.NetworkZones == nil {
		c.Resolver.NetworkZones = d.NetworkZones
	}
	return c, nil
}

// PickEngine decides which engine runs.
func PickEngine(c Config, p Paths, goos string) string {
	if c.Engine != "" {
		return c.Engine
	}
	if goos == "darwin" && p.Program != "" {
		if _, err := os.Stat(p.Program); err == nil {
			return "controller"
		}
	}
	return "go"
}

// GoEngine runs the resolver and points the system's DNS at it.
//
// The order is the controller's: the resolver must answer its health query before
// the system is pointed at it, and the original settings are saved first (sysdns).
// When the service stops it gives the system its DNS back.
type GoEngine struct {
	Resolver *resolver.Resolver
	DNS      sysdns.Switcher
	// Manage is false in dev mode: the resolver runs, the system is left alone.
	Manage bool
	// Santa makes the engine keep Santa's app rules in step (macOS).
	Santa *Paths
	// Apps closes the running apps of the active lists once a minute (macOS).
	Apps *apps.Closer
	// Local picks the addresses to point the system at. Tests replace it, since only
	// port 53 counts for real.
	Local func(bound []string) []string

	mu         sync.Mutex
	started    bool
	startErr   string
	healthErr  string
	pointErr   string
	lastActive string
	pointed    bool
}

func NewGoEngine(c resolver.Config, sw sysdns.Switcher, manage bool) *GoEngine {
	return &GoEngine{Resolver: resolver.New(c), DNS: sw, Manage: manage}
}

// Start serves the policy. If the resolver cannot listen (port 53 taken, for example
// by the Python controller's dnsmasq), the service keeps running so the app can show
// why, and Tick tries again every minute. Nothing is pointed anywhere until then.
func (e *GoEngine) Start(p core.Policy) {
	e.Resolver.SetPolicy(p)
	e.Resolver.SetNetworkDNS(e.DNS.NetworkDNS())
	e.tryStart()
	e.reconcile()
}

func (e *GoEngine) tryStart() {
	e.mu.Lock()
	defer e.mu.Unlock()
	if e.started {
		return
	}
	if err := e.Resolver.Start(); err != nil {
		if e.startErr != err.Error() {
			log.Printf("resolver: %v", err)
		}
		e.startErr = err.Error()
		return
	}
	e.started, e.startErr = true, ""
	log.Printf("resolver: listening on %s", strings.Join(e.Resolver.Bound(), ", "))
}

// reconcile checks the resolver and points new network services at it.
func (e *GoEngine) reconcile() {
	e.mu.Lock()
	started := e.started
	e.mu.Unlock()
	if !started {
		return
	}
	bound := e.Resolver.Bound()
	err := resolver.Health(bound[0], 2*time.Second)
	e.mu.Lock()
	defer e.mu.Unlock()
	if err != nil {
		if e.healthErr == "" {
			log.Printf("resolver: no answer to the health query, the system is not pointed at it: %v", err)
		}
		e.healthErr = err.Error()
		return
	}
	e.healthErr = ""
	if !e.Manage {
		return
	}
	pick := e.Local
	if pick == nil {
		pick = resolver.LocalServers
	}
	local := pick(bound)
	if len(local) == 0 {
		e.pointErr = "the resolver does not listen on port 53, so the system cannot be pointed at it"
		return
	}
	changed, err := e.DNS.Point(local)
	if err != nil {
		if e.pointErr != err.Error() {
			log.Printf("pointing the system's DNS failed: %v", err)
		}
		e.pointErr = err.Error()
		return
	}
	e.pointErr, e.pointed = "", true
	if changed > 0 {
		log.Printf("pointed %d network service(s) at Extra Blocker", changed)
		e.DNS.FlushCaches()
	}
}

// Apply makes a new policy take effect at once: the resolver uses it for the next
// query, and the system's DNS cache is emptied so no old answer outlives it.
func (e *GoEngine) Apply(p core.Policy) (string, error) {
	e.Resolver.SetPolicy(p)
	e.DNS.FlushCaches()
	if e.Santa != nil {
		SyncSanta(*e.Santa, p)
	}
	return "Applied by Extra Blocker's resolver.", nil
}

// Tick runs once a minute.
func (e *GoEngine) Tick(p core.Policy) {
	e.tryStart()
	if ns := e.DNS.NetworkDNS(); !slices.Equal(ns, e.Resolver.NetworkDNS()) {
		e.Resolver.SetNetworkDNS(ns)
	}
	// A schedule switching on or off empties the cache, so it takes effect now.
	active := strings.Join(e.Resolver.Matcher().Active, ",")
	e.mu.Lock()
	changed := e.lastActive != "" && active != e.lastActive
	e.lastActive = active
	e.mu.Unlock()
	if changed {
		e.DNS.FlushCaches()
	}
	e.reconcile()
	if e.Santa != nil {
		SyncSanta(*e.Santa, p)
	}
	closeApps(e.Apps, p)
}

// closeApps closes the running apps of the active lists and logs what it closed.
func closeApps(c *apps.Closer, p core.Policy) {
	if c == nil {
		return
	}
	rep := c.Tick(p, time.Now())
	for _, closed := range rep.Closed {
		log.Printf("closed %s", closed)
	}
	if len(rep.Warned) > 0 {
		log.Printf("warned about %s", strings.Join(rep.Warned, ", "))
	}
}

func (e *GoEngine) Status() Status {
	e.mu.Lock()
	started, startErr, pointErr, manage := e.started, e.startErr, e.pointErr, e.Manage
	e.mu.Unlock()
	st := e.Resolver.Stats()
	s := Status{Engine: "go", RulesInSync: true, Stats: &st, NetworkDNS: e.Resolver.NetworkDNS()}
	if !manage {
		s.Engine = "go-dev"
	}
	if started {
		s.Listening = e.Resolver.Bound()
		if err := resolver.Health(s.Listening[0], time.Second); err == nil {
			s.ResolverAnswering = true
		} else {
			s.Problems = append(s.Problems, "The resolver does not answer the health query: "+err.Error())
		}
	} else if startErr != "" {
		s.Problems = append(s.Problems, "The resolver could not start: "+startErr)
	}
	if manage {
		n, total, err := e.DNS.Pointing()
		s.ServicesLine = fmt.Sprintf("%d of %d", n, total)
		if err != nil {
			s.Problems = append(s.Problems, err.Error())
		}
		if pointErr != "" {
			s.Problems = append(s.Problems, "The system's DNS does not point here: "+pointErr)
		}
	} else {
		s.ServicesLine = "trial mode, the system's DNS is not changed"
	}
	s.Raw = fmt.Sprintf("Queries %d, blocked %d, forwarded %d, failed %d since %s",
		st.Queries, st.Blocked, st.Forwarded, st.Failed, st.Since.Format("2006-01-02 15:04"))
	return s
}

// Stop gives the system its DNS back, then stops the resolver.
func (e *GoEngine) Stop() {
	if e.Manage {
		r, err := e.DNS.Restore(false)
		if err != nil {
			log.Printf("restoring DNS on stop: %v (run: sudo extrablocker stop)", err)
		} else if r.Restored > 0 || len(r.Skipped) > 0 {
			log.Printf("restored DNS on stop: %s", strings.TrimSpace(r.Text()))
		}
		e.DNS.FlushCaches()
	}
	e.Resolver.Close()
}

// NewEngine builds the engine config.json asks for.
func NewEngine(c Config, p Paths, goos string, manage bool) (Enforcer, error) {
	switch PickEngine(c, p, goos) {
	case "controller":
		if goos != "darwin" {
			return nil, errors.New("the controller engine exists only on macOS")
		}
		return ControllerBridge{Paths: p, Apps: apps.New()}, nil
	case "go":
		sw := sysdns.Switcher(sysdns.None{})
		if manage {
			sw = sysdns.For(goos)
		}
		e := NewGoEngine(c.Resolver, sw, manage)
		if goos == "darwin" && manage {
			santa := p
			e.Santa = &santa
			e.Apps = apps.New()
		}
		return e, nil
	}
	return nil, fmt.Errorf("unknown engine %q (go or controller)", c.Engine)
}

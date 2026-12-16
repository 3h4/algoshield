package service

import (
	"errors"
	"net"
	"path/filepath"
	"strings"
	"sync"
	"testing"
	"time"

	"extrablocker/core"
	"extrablocker/resolver"
	"extrablocker/sysdns"
)

// recorder is a switcher that only writes down what it was asked to do.
type recorder struct {
	mu    sync.Mutex
	calls []string
}

func (r *recorder) add(s string) { r.mu.Lock(); r.calls = append(r.calls, s); r.mu.Unlock() }
func (r *recorder) log() string  { r.mu.Lock(); defer r.mu.Unlock(); return strings.Join(r.calls, ",") }
func (r *recorder) Point(local []string) (int, error) {
	r.add("point " + strings.Join(local, " "))
	return 1, nil
}
func (r *recorder) Restore(reset bool) (sysdns.Report, error) {
	r.add("restore")
	return sysdns.Report{Restored: 1}, nil
}
func (r *recorder) Pointing() (int, int, error) { return 1, 1, nil }
func (r *recorder) NetworkDNS() []string        { return nil }
func (r *recorder) FlushCaches()                { r.add("flush") }

func pol() core.Policy {
	p := core.EnsureDNSList(core.Policy{Version: 1, Lists: []core.List{core.NewList("list-1", "A", "#000000")}})
	p.Lists[0].Blocks = []string{"youtube.com"}
	p.Normalize()
	return p
}

func TestEnginePointsOnlyAfterTheHealthQuery(t *testing.T) {
	rec := &recorder{}
	e := NewGoEngine(resolver.Config{Listen: []string{"127.0.0.1:0"}, Upstreams: []string{"127.0.0.1:9"}}, rec, true)
	e.Local = func(bound []string) []string { return []string{"127.0.0.1"} }
	e.Start(pol())
	defer e.Resolver.Close()
	if got := rec.log(); !strings.HasPrefix(got, "point 127.0.0.1") {
		t.Fatalf("a healthy resolver must be pointed at: %s", got)
	}
	st := e.Status()
	if !st.ResolverAnswering || st.ServicesLine != "1 of 1" || st.Engine != "go" || len(st.Problems) != 0 {
		t.Errorf("status: %+v", st)
	}
	if _, err := e.Apply(pol()); err != nil || !strings.Contains(rec.log(), "flush") {
		t.Errorf("applying must empty the system's cache: %v %s", err, rec.log())
	}
	e.Stop()
	if got := rec.log(); !strings.Contains(got, "restore") {
		t.Errorf("stopping must give DNS back: %s", got)
	}
}

func TestEngineNeverPointsAtAResolverThatCannotListen(t *testing.T) {
	// Someone else (dnsmasq, for example) holds the address.
	busy, err := net.ListenPacket("udp", "127.0.0.1:0")
	if err != nil {
		t.Fatal(err)
	}
	addr := busy.LocalAddr().String()
	rec := &recorder{}
	e := NewGoEngine(resolver.Config{Listen: []string{addr}, Upstreams: []string{"127.0.0.1:9"}}, rec, true)
	e.Local = func([]string) []string { return []string{"127.0.0.1"} }
	e.Start(pol())
	if strings.Contains(rec.log(), "point") {
		t.Fatalf("pointed at a resolver that is not running: %s", rec.log())
	}
	st := e.Status()
	if st.ResolverAnswering || len(st.Problems) == 0 || !strings.Contains(st.Problems[0], "could not start") {
		t.Errorf("the problem must be visible: %+v", st)
	}
	// The address becomes free: the next minute's tick starts it and points.
	busy.Close()
	e.Tick(pol())
	defer e.Resolver.Close()
	if !strings.Contains(rec.log(), "point") {
		t.Errorf("the tick must start the resolver and point: %s", rec.log())
	}
}

func TestDevModeLeavesTheSystemAlone(t *testing.T) {
	rec := &recorder{}
	e := NewGoEngine(resolver.Config{Listen: []string{"127.0.0.1:0"}, Upstreams: []string{"127.0.0.1:9"}}, rec, false)
	e.Start(pol())
	e.Tick(pol())
	e.Stop()
	if got := rec.log(); strings.Contains(got, "point") || strings.Contains(got, "restore") {
		t.Errorf("dev mode must not touch system DNS: %s", got)
	}
}

func TestConfigAndEngineChoice(t *testing.T) {
	dir := t.TempDir()
	p := PathsUnder(dir)
	c, err := LoadConfig(p.Config)
	if err != nil || len(c.Resolver.Upstreams) == 0 || c.Resolver.Listen[0] != "127.0.0.1:53" {
		t.Fatalf("defaults: %+v %v", c, err)
	}
	if PickEngine(c, p, "linux") != "go" {
		t.Error("linux runs the Go engine")
	}
	c.Engine = "controller"
	if _, err := NewEngine(c, p, "linux", false); err == nil {
		t.Error("the controller exists only on macOS")
	}
}

// failing is a runner where every command fails, like a broken installation.
type failing struct{ ran []string }

func (f *failing) Run(_ time.Duration, name string, args ...string) (string, error) {
	f.ran = append(f.ran, name+" "+strings.Join(args, " "))
	return "", errors.New("failed")
}

func TestRecoverGivesDNSBackWhateverElseFails(t *testing.T) {
	old := santaApplied
	santaApplied = func(string) string { return filepath.Join(t.TempDir(), "santa-applied.json") }
	defer func() { santaApplied = old }()
	for _, goos := range []string{"darwin", "linux", "windows"} {
		rec := &recorder{}
		run := &failing{}
		out, err := Recover(goos, run, rec)
		if err != nil {
			t.Errorf("%s: %v", goos, err)
		}
		if got := rec.log(); got != "restore,flush" {
			t.Errorf("%s: DNS must be given back and the cache emptied, got %q", goos, got)
		}
		if text := out.Text(); !strings.Contains(text, "Gave the DNS back to 1 network service.") {
			t.Errorf("%s: report:\n%s", goos, text)
		}
		if len(run.ran) == 0 || !(strings.Contains(run.ran[0], "bootout") || strings.Contains(run.ran[0], "systemctl stop") || strings.Contains(run.ran[0], "schtasks")) {
			t.Errorf("%s: the service is stopped first: %v", goos, run.ran)
		}
	}
}

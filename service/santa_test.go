package service

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"extrablocker/core"
	"extrablocker/locale/lang"
	"extrablocker/santa"
)

// fakeSanta stands in for santactl: it answers status as running or not, and
// records the rules it is asked to add and remove.
type fakeSanta struct {
	running bool
	failAt  int // the rule command that fails, counted from 1. 0: none.
	calls   []string
	rec     *recorder
}

func (f *fakeSanta) run(_ time.Duration, name string, args ...string) (string, error) {
	line := strings.Join(args, " ")
	if len(args) > 0 && args[0] == "status" {
		if f.running {
			return `{"daemon":{"mode":"Monitor"}}`, nil
		}
		return "An error occurred communicating with the Santa daemon.", errors.New("exit status 1")
	}
	f.calls = append(f.calls, line)
	if f.rec != nil {
		f.rec.add("santactl " + line)
	}
	if f.failAt == len(f.calls) {
		return "An error occurred communicating with the Santa daemon.", errors.New("exit status 1")
	}
	return "Added rule.", nil
}

// Run makes it a sysdns.Runner for Recover.
func (f *fakeSanta) Run(timeout time.Duration, name string, args ...string) (string, error) {
	if name != santa.Ctl {
		return "", errors.New("not santactl")
	}
	return f.run(timeout, name, args...)
}

func withSanta(t *testing.T, installed bool, f *fakeSanta) {
	t.Helper()
	oldStat, oldRun := santa.Stat, santaRun
	t.Cleanup(func() { santa.Stat, santaRun = oldStat, oldRun })
	santa.Stat = func(string) (fs.FileInfo, error) {
		if installed {
			return nil, nil
		}
		return nil, fs.ErrNotExist
	}
	santaRun = f.run
}

func appPolicy() core.Policy {
	p := core.EnsureDNSList(core.Policy{Version: 1, Lists: []core.List{core.NewList("list-1", "Kväll", "#000000")}})
	p.Lists[0].Apps = []core.AppRule{
		{Name: "Stats", Kind: core.KindSigningID, TeamID: "RP2S87B72W", BundleID: "eu.exelban.Stats"},
		{Name: "Google", Kind: core.KindTeamID, TeamID: "EQHXZ8M8AV"},
		{Name: "Safari", Kind: core.KindPlatform, BundleID: "com.apple.Safari"},
		{Name: "Spel", Kind: core.KindPath, Path: "/Applications/CrossOver.app/spel.exe"},
		{Name: "Skript", Kind: core.KindUnsigned, Path: "/Users/x/bin/skript"},
	}
	p.Normalize()
	return p
}

func applied(t *testing.T, path string) []string {
	t.Helper()
	data, err := os.ReadFile(path)
	if err != nil {
		return nil
	}
	var list []string
	if err := json.Unmarshal(data, &list); err != nil {
		t.Fatal(err)
	}
	return list
}

func TestSantaRulesLeaveOutWhatSantaCannotMatch(t *testing.T) {
	got := strings.Join(sortedRules(SantaRules(appPolicy(), 0)), "|")
	want := "signingid RP2S87B72W:eu.exelban.Stats|signingid platform:com.apple.Safari|teamid EQHXZ8M8AV"
	if got != want {
		t.Fatalf("got %q, want %q", got, want)
	}
}

func TestSantaNeverBlocksWhatRecoveryNeeds(t *testing.T) {
	p := appPolicy()
	p.Lists[0].Apps = append(p.Lists[0].Apps,
		core.AppRule{Name: "Terminal", Kind: core.KindPlatform, BundleID: "com.apple.Terminal"},
		core.AppRule{Name: "Systeminställningar", Kind: core.KindPlatform, BundleID: "com.apple.systempreferences"})
	for rule := range SantaRules(p, 0) {
		if strings.Contains(rule, "Terminal") || strings.Contains(rule, "systempreferences") {
			t.Errorf("a Santa rule for %s", rule)
		}
	}
}

func TestOnlyARealServiceOnAMacClosesApps(t *testing.T) {
	p := PathsUnder(t.TempDir())
	c := DefaultConfig()
	for _, x := range []struct {
		goos   string
		manage bool
		closes bool
	}{{"darwin", true, true}, {"darwin", false, false}, {"linux", true, false}, {"windows", true, false}} {
		e, err := NewEngine(c, p, x.goos, x.manage)
		if err != nil {
			t.Fatal(err)
		}
		g, ok := e.(*GoEngine)
		if !ok {
			t.Fatalf("%s: %T", x.goos, e)
		}
		if (g.Apps != nil) != x.closes {
			t.Errorf("%s manage=%v: closes apps %v", x.goos, x.manage, g.Apps != nil)
		}
	}
}

func TestSyncSantaWaitsUntilSantaIsApproved(t *testing.T) {
	p := PathsUnder(t.TempDir())
	f := &fakeSanta{running: false}
	withSanta(t, true, f)
	SyncSanta(p, appPolicy())
	if len(f.calls) != 0 {
		t.Fatalf("rules sent to a Santa that does not run: %v", f.calls)
	}
	if got := applied(t, p.Santa); len(got) != 0 {
		t.Fatalf("rules recorded as applied: %v", got)
	}
	// Approved: the next minute applies them all.
	f.running = true
	SyncSanta(p, appPolicy())
	if len(f.calls) != 3 || len(applied(t, p.Santa)) != 3 {
		t.Fatalf("calls %v, applied %v", f.calls, applied(t, p.Santa))
	}
	for _, c := range f.calls {
		if !strings.HasPrefix(c, "rule --block --") {
			t.Errorf("not a block rule: %q", c)
		}
	}
	// Nothing changed: Santa is not asked again.
	f.calls = nil
	SyncSanta(p, appPolicy())
	if len(f.calls) != 0 {
		t.Fatalf("asked again with nothing to change: %v", f.calls)
	}
	// The list goes away: its rules are removed, and only those.
	empty := appPolicy()
	empty.Lists[0].Apps = nil
	SyncSanta(p, empty)
	if len(f.calls) != 3 || len(applied(t, p.Santa)) != 0 {
		t.Fatalf("calls %v, applied %v", f.calls, applied(t, p.Santa))
	}
	for _, c := range f.calls {
		if !strings.HasPrefix(c, "rule --remove --") {
			t.Errorf("not a removal: %q", c)
		}
	}
}

func TestSyncSantaForgetsRulesWhenSantaIsGone(t *testing.T) {
	p := PathsUnder(t.TempDir())
	if err := os.WriteFile(p.Santa, []byte(`["teamid EQHXZ8M8AV"]`), 0o644); err != nil {
		t.Fatal(err)
	}
	f := &fakeSanta{running: true}
	withSanta(t, false, f)
	SyncSanta(p, appPolicy())
	if _, err := os.Stat(p.Santa); err == nil {
		t.Fatal("a Santa installed later would never get the rule")
	}
	if len(f.calls) != 0 {
		t.Fatalf("santactl called although it is missing: %v", f.calls)
	}
}

func TestStopLiftsTheAppRulesAfterDNS(t *testing.T) {
	dir := t.TempDir()
	file := filepath.Join(dir, "santa-applied.json")
	old := santaApplied
	santaApplied = func(string) string { return file }
	defer func() { santaApplied = old }()
	if err := os.WriteFile(file, []byte(`["signingid platform:com.apple.Safari","teamid EQHXZ8M8AV"]`), 0o644); err != nil {
		t.Fatal(err)
	}
	rec := &recorder{}
	f := &fakeSanta{running: true, rec: rec}
	withSanta(t, true, f)
	out, err := Recover("darwin", f, rec)
	if err != nil {
		t.Fatal(err)
	}
	if text := out.Text(); !strings.Contains(text, "Removed Extra Blocker's app rules in Santa (2).") {
		t.Fatalf("report:\n%s", text)
	}
	log := rec.log()
	if !strings.HasPrefix(log, "restore,santactl rule --remove") || !strings.HasSuffix(log, "flush") {
		t.Fatalf("DNS first, then the apps: %s", log)
	}
	if got := applied(t, file); len(got) != 0 {
		t.Fatalf("still recorded: %v", got)
	}
	// Linux and Windows have no Santa.
	if err := os.WriteFile(file, []byte(`["teamid EQHXZ8M8AV"]`), 0o644); err != nil {
		t.Fatal(err)
	}
	f.calls = nil
	_, _ = Recover("linux", f, &recorder{})
	if len(f.calls) != 0 {
		t.Fatalf("santactl on Linux: %v", f.calls)
	}
}

func TestStopGivesUpOnASantaThatDoesNotAnswer(t *testing.T) {
	file := filepath.Join(t.TempDir(), "santa-applied.json")
	if err := os.WriteFile(file, []byte(`["signingid platform:com.apple.Safari","signingid RP2S87B72W:eu.exelban.Stats","teamid EQHXZ8M8AV"]`), 0o644); err != nil {
		t.Fatal(err)
	}
	f := &fakeSanta{running: true, failAt: 2}
	withSanta(t, true, f)
	key, args := liftSanta(file, f)
	if len(f.calls) != 2 {
		t.Fatalf("kept trying after a failure: %v", f.calls)
	}
	if msg := lang.T(key, args...); !strings.Contains(msg, "2 of 3 app rules are still there") {
		t.Fatalf("message: %s", msg)
	}
	if got := applied(t, file); len(got) != 2 {
		t.Fatalf("the rules left must stay recorded, so the service can remove them later: %v", got)
	}
}

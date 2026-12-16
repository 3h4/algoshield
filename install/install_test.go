package install

import (
	"bytes"
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"

	"extrablocker/core"
	"extrablocker/service"
)

func fakeRelease(t *testing.T, names ...string) string {
	t.Helper()
	dir := t.TempDir()
	for _, n := range names {
		if err := os.WriteFile(filepath.Join(dir, n), []byte("#!/bin/sh\necho "+n+"\n"), 0o755); err != nil {
			t.Fatal(err)
		}
	}
	return dir
}

func seedFile(t *testing.T) string {
	t.Helper()
	p := core.Policy{Version: 1, Lists: []core.List{core.NewList("list-1", "Distractions", "#D23A2A")}}
	p.Lists[0].Blocks = []string{"youtube.com", "*.se"}
	p.Lists[0].Exceptions = []string{"smhi.se"}
	path := filepath.Join(t.TempDir(), "export.ctbbl")
	if err := os.WriteFile(path, core.ExportColdTurkey(p), 0o644); err != nil {
		t.Fatal(err)
	}
	return path
}

// The network zones in config.json are the computer's own and survive a reinstall.
func TestReinstallKeepsNetworkZones(t *testing.T) {
	from := fakeRelease(t, "extrablocker", "extrablockerd")
	root := t.TempDir()
	paths := service.PathsFor("darwin")
	old := []byte(`{"engine": "go", "resolver": {"networkZones": ["office.example.se"]}}`)
	if err := writeAtomic(stage(root, paths.Config), old, 0o644); err != nil {
		t.Fatal(err)
	}
	o := Options{GOOS: "darwin", Root: root, From: from, Engine: "go", Seed: seedFile(t), NoSanta: true, NoBrowserPolicy: true}
	plan, err := Install(o)
	if err != nil {
		t.Fatal(err)
	}
	if err := Run(plan, o, &bytes.Buffer{}); err != nil {
		t.Fatal(err)
	}
	cfg, err := service.LoadConfig(stage(root, paths.Config))
	if err != nil || len(cfg.Resolver.NetworkZones) != 1 || cfg.Resolver.NetworkZones[0] != "office.example.se" {
		t.Errorf("the network zones must survive a reinstall: %+v %v", cfg.Resolver, err)
	}
}

func TestStagedInstallAndUninstallOnMac(t *testing.T) {
	from := fakeRelease(t, "extrablocker", "extrablockerd")
	app := filepath.Join(from, "Extra Blocker.app", "Contents")
	_ = os.MkdirAll(filepath.Join(app, "MacOS"), 0o755)
	_ = os.WriteFile(filepath.Join(app, "Info.plist"), []byte("<plist/>"), 0o644)
	_ = os.WriteFile(filepath.Join(app, "MacOS", "ExtraBlocker"), []byte("bin"), 0o755)
	root := t.TempDir()
	o := Options{GOOS: "darwin", Root: root, From: from, Engine: "go", Seed: seedFile(t)}
	plan, err := Install(o)
	if err != nil {
		t.Fatal(err)
	}
	var out bytes.Buffer
	if err := Run(plan, o, &out); err != nil {
		t.Fatalf("%v\n%s", err, out.String())
	}
	at := func(p string) string { return stage(root, p) }
	for _, p := range []string{"/usr/local/bin/extrablocker", "/usr/local/bin/extrablockerd"} {
		info, err := os.Stat(at(p))
		if err != nil || info.Mode().Perm() != 0o755 {
			t.Errorf("%s: %v %v", p, err, info)
		}
	}
	if _, err := os.Stat(at("/Applications/Extra Blocker.app/Contents/MacOS/ExtraBlocker")); err != nil {
		t.Error("the app must be copied")
	}
	plist := at(service.LaunchdPlist)
	if _, err := os.Stat("/usr/bin/plutil"); err == nil {
		if res, err := exec.Command("/usr/bin/plutil", "-lint", plist).CombinedOutput(); err != nil {
			t.Errorf("plist: %s", res)
		}
	}
	data, _ := os.ReadFile(plist)
	if !strings.Contains(string(data), "<string>/usr/local/bin/extrablockerd</string><string>run</string>") {
		t.Errorf("plist content:\n%s", data)
	}
	paths := service.PathsFor("darwin")
	cfg, err := service.LoadConfig(at(paths.Config))
	if err != nil || cfg.Engine != "go" || len(cfg.Resolver.Upstreams) == 0 {
		t.Errorf("config: %+v %v", cfg, err)
	}
	var pol core.Policy
	raw, _ := os.ReadFile(at(paths.Policy))
	if err := json.Unmarshal(raw, &pol); err != nil {
		t.Fatal(err)
	}
	if problems := core.Validate(pol); len(problems) > 0 || core.FindDNSList(&pol) == nil || len(pol.Lists[0].Blocks) != 2 {
		t.Errorf("seeded policy: %v %+v", problems, pol.Lists)
	}
	if !strings.Contains(out.String(), "test folder: /bin/launchctl bootstrap system") {
		t.Errorf("commands must only be listed in a staging folder:\n%s", out.String())
	}
	// Installing again keeps the policy that is there.
	plan2, _ := Install(o)
	if !strings.Contains(plan2.Text(), "The policy that is already there is kept") {
		t.Error("a second install must keep the policy")
	}

	un, err := Uninstall(Options{GOOS: "darwin", Root: root, Purge: true}, func() error { return nil })
	if err != nil {
		t.Fatal(err)
	}
	out.Reset()
	if err := Run(un, Options{GOOS: "darwin", Root: root}, &out); err != nil {
		t.Fatalf("%v\n%s", err, out.String())
	}
	for _, p := range []string{"/usr/local/bin/extrablocker", "/usr/local/bin/extrablockerd", service.LaunchdPlist, paths.Dir, "/Applications/Extra Blocker.app"} {
		if _, err := os.Stat(at(p)); !os.IsNotExist(err) {
			t.Errorf("%s should be gone", p)
		}
	}
	if !strings.Contains(un.Text(), "Give the DNS back") || un.Steps[0].Func == nil {
		t.Error("uninstalling starts by giving DNS back")
	}
}

func TestPlansForLinuxAndWindows(t *testing.T) {
	linux, err := Install(Options{GOOS: "linux", From: fakeRelease(t, "extrablocker", "extrablockerd")})
	if err != nil {
		t.Fatal(err)
	}
	text := linux.Text()
	for _, want := range []string{"/etc/systemd/system/extrablocker.service", "systemctl enable extrablocker.service", "/var/lib/extrablocker/config.json", "sudo extrablocker stop"} {
		if !strings.Contains(text, want) {
			t.Errorf("linux plan lacks %q:\n%s", want, text)
		}
	}
	if !strings.Contains(systemdUnit("/usr/local/bin/extrablockerd"), "ExecStart=/usr/local/bin/extrablockerd run") {
		t.Error("unit")
	}
	win, err := Install(Options{GOOS: "windows", From: fakeRelease(t, "extrablocker.exe", "extrablockerd.exe")})
	if err != nil {
		t.Fatal(err)
	}
	text = win.Text()
	for _, want := range []string{`C:\Program Files\ExtraBlocker\extrablockerd.exe`, "*S-1-5-32-545:(OI)(CI)RX", "/SC ONSTART /RU SYSTEM", `C:\ProgramData\ExtraBlocker\config.json`} {
		if !strings.Contains(text, want) {
			t.Errorf("windows plan lacks %q:\n%s", want, text)
		}
	}
	if _, err := Install(Options{GOOS: "linux", From: t.TempDir()}); err == nil {
		t.Error("a missing program must stop the plan")
	}
	if _, err := Install(Options{GOOS: "linux", Engine: "controller", From: fakeRelease(t, "extrablocker", "extrablockerd")}); err == nil {
		t.Error("the controller engine exists only on macOS")
	}
}

func TestRefusesAProgramFolderOthersCanWrite(t *testing.T) {
	dir := t.TempDir() // owned by the person running the test, not root
	if err := rootOnly("", dir); err == nil {
		t.Error("a folder the daily account owns must be refused")
	}
}

func TestHandAddedDomainsAreCarriedOver(t *testing.T) {
	p := core.Policy{Version: 1, Lists: []core.List{core.NewList("list-1", "Distractions", "#D23A2A")}}
	p.Lists[0].Blocks = []string{"youtube.com"}
	raw := []byte(`{"version": 1, "additions": [
		{"domain": "twitch.tv", "block": "Distractions", "added": "2026-12-01"},
		{"domain": "youtube.com", "block": "Distractions"},
		{"domain": "x.com", "block": "Old list"}]}`)
	added, orphans, err := mergeAdditions(&p, raw)
	if err != nil || added != 1 || len(orphans) != 1 {
		t.Fatalf("added %d, orphans %v, %v", added, orphans, err)
	}
	if p.Lists[0].Blocks[1] != "twitch.tv" {
		t.Errorf("blocks: %v", p.Lists[0].Blocks)
	}
	if _, _, err := mergeAdditions(&p, []byte(`{"version": 2}`)); err == nil {
		t.Error("an unknown format must be refused")
	}
}

func TestBrowserPolicyAndAppPerSystem(t *testing.T) {
	// macOS: the profile is written and opened for approval, unless asked not to.
	from := fakeRelease(t, "extrablocker", "extrablockerd")
	root := t.TempDir()
	o := Options{GOOS: "darwin", Root: root, From: from, Seed: seedFile(t)}
	plan, err := Install(o)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(plan.Text(), "Open the profile so that you can approve it") || !strings.Contains(plan.Text(), "System Settings") {
		t.Errorf("mac plan lacks the profile:\n%s", plan.Text())
	}
	var out bytes.Buffer
	if err := Run(plan, o, &out); err != nil {
		t.Fatal(err)
	}
	profile := stage(root, "/Library/Application Support/ExtraBlocker/protect/extrablocker-dns.mobileconfig")
	if data, err := os.ReadFile(profile); err != nil || !strings.Contains(string(data), "DnsOverHttpsMode") {
		t.Errorf("profile: %v", err)
	}
	if _, err := os.Stat("/usr/bin/plutil"); err == nil {
		if res, err := exec.Command("/usr/bin/plutil", "-lint", profile).CombinedOutput(); err != nil {
			t.Errorf("profile: %s", res)
		}
	}
	o.NoBrowserPolicy = true
	if plan, _ := Install(o); strings.Contains(plan.Text(), "profilen") {
		t.Error("--no-browser-policy must leave the browsers alone")
	}

	// Linux: policy files, the app with a menu entry, and someone else's Firefox policy
	// left alone, before and after.
	lfrom := fakeRelease(t, "extrablocker", "extrablockerd", "extrablocker-app", "extrablocker.png")
	lroot := t.TempDir()
	firefox := stage(lroot, "/etc/firefox/policies/policies.json")
	_ = os.MkdirAll(filepath.Dir(firefox), 0o755)
	_ = os.WriteFile(firefox, []byte(`{"policies": {"DisableTelemetry": true}}`), 0o644)
	lo := Options{GOOS: "linux", Root: lroot, From: lfrom}
	lplan, err := Install(lo)
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(lplan.Text(), "is already there with other content") {
		t.Errorf("an existing Firefox policy must be named:\n%s", lplan.Text())
	}
	out.Reset()
	if err := Run(lplan, lo, &out); err != nil {
		t.Fatal(err)
	}
	if data, _ := os.ReadFile(firefox); !strings.Contains(string(data), "DisableTelemetry") {
		t.Error("someone else's Firefox policy was overwritten")
	}
	if _, err := os.Stat(stage(lroot, "/etc/opt/chrome/policies/managed/extrablocker.json")); err != nil {
		t.Error("the Chrome policy must be written")
	}
	entry, err := os.ReadFile(stage(lroot, "/usr/share/applications/extrablocker.desktop"))
	if err != nil || !strings.Contains(string(entry), "Exec=/usr/local/bin/extrablocker-app") {
		t.Errorf("menu entry: %v %s", err, entry)
	}
	if _, err := os.Stat(stage(lroot, "/usr/share/icons/hicolor/256x256/apps/extrablocker.png")); err != nil {
		t.Error("the icon must be installed")
	}
	un, _ := Uninstall(Options{GOOS: "linux", Root: lroot}, func() error { return nil })
	if !strings.Contains(un.Text(), "extrablocker.desktop") || !strings.Contains(un.Text(), "only if the file is still Extra Blocker's") {
		t.Errorf("linux uninstall:\n%s", un.Text())
	}
	ours := stage(lroot, "/etc/opt/chrome/policies/managed/extrablocker.json")
	data, _ := os.ReadFile(ours)
	if err := removeIfOurs(firefox, string(data)); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(firefox); err != nil {
		t.Error("removeIfOurs must leave a file with other content")
	}
	if err := removeIfOurs(ours, string(data)); err != nil {
		t.Fatal(err)
	}
	if _, err := os.Stat(ours); !os.IsNotExist(err) {
		t.Error("removeIfOurs must remove ExtraBlocker's own file")
	}

	// Windows: the app in Program Files, a Start menu shortcut, the registry policy.
	wplan, err := Install(Options{GOOS: "windows", From: fakeRelease(t, "extrablocker.exe", "extrablockerd.exe", "Extra Blocker.exe")})
	if err != nil {
		t.Fatal(err)
	}
	text := wplan.Text()
	for _, want := range []string{`C:\Program Files\ExtraBlocker\Extra Blocker.exe`, "Start menu", "Extra Blocker.lnk", "browser-policy.ps1"} {
		if !strings.Contains(text, want) {
			t.Errorf("windows plan lacks %q:\n%s", want, text)
		}
	}
}

func TestWindowsProgramNamesAreDistinct(t *testing.T) {
	l := layoutFor("windows")
	if strings.EqualFold(l.cli, l.app) || strings.EqualFold(l.cli, l.daemon) || strings.EqualFold(l.app, l.daemon) {
		t.Fatal("Windows program paths must be distinct even on a case-insensitive filesystem")
	}
}

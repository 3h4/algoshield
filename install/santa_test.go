package install

import (
	"bytes"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"extrablocker/santa"
)

// macWithSanta stages a Mac where Santa of the given version is installed ("" for
// none) and a release folder that carries the pinned Santa package.
func macWithSanta(t *testing.T, installed string, withPkg bool) (root, from string) {
	t.Helper()
	root = t.TempDir()
	from = fakeRelease(t, "extrablocker", "extrablockerd")
	if withPkg {
		if err := os.WriteFile(filepath.Join(from, santa.Pinned().File), []byte("pkg"), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	if installed != "" {
		contents := filepath.Join(root, santa.App, "Contents")
		if err := os.MkdirAll(contents, 0o755); err != nil {
			t.Fatal(err)
		}
		plist := `<?xml version="1.0" encoding="UTF-8"?><plist version="1.0"><dict>` +
			`<key>CFBundleShortVersionString</key><string>` + installed + `</string></dict></plist>`
		if err := os.WriteFile(filepath.Join(contents, "Info.plist"), []byte(plist), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	return root, from
}

func santaSteps(p Plan) []string {
	var titles []string
	for _, s := range p.Steps {
		if strings.Contains(s.Title, "Santa") {
			titles = append(titles, s.Title)
		}
	}
	return titles
}

func notesWith(p Plan, word string) string {
	for _, n := range p.Notes {
		if strings.Contains(n, word) {
			return n
		}
	}
	return ""
}

func TestSantaIsInstalledOnlyWhereItBelongs(t *testing.T) {
	if _, err := os.Stat("/usr/bin/plutil"); err != nil {
		t.Skip("reading the installed version needs plutil (macOS)")
	}
	rel := santa.Pinned()
	cases := []struct {
		name      string
		installed string
		withPkg   bool
		macOS     string
		noSanta   bool
		step      string // the Santa step, "" for none
		note      string // a word the notes must have
	}{
		{"no Santa yet", "", true, "14.6", false, "Install Santa " + rel.Version + " to stop apps", "Full Disk Access"},
		{"an older Santa", "2026.9", true, "14.6", false, "Update Santa 2026.9 to " + rel.Version, "Full Disk Access"},
		{"the same Santa", rel.Version, true, "14.6", false, "", "left alone"},
		{"a newer Santa", "2099.1", true, "15.1", false, "", "2099.1 is already there"},
		{"macOS too old", "", true, "13.6", false, "", "needs macOS " + rel.MacOS},
		{"no package here", "", false, "14.6", false, "", "The installer package for Mac has Santa"},
		{"an older Santa and no package", "2026.9", false, "14.6", false, "", ""},
		{"left out", "", true, "14.6", true, "", ""},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			root, from := macWithSanta(t, c.installed, c.withPkg)
			plan, err := Install(Options{GOOS: "darwin", Root: root, From: from, MacOS: c.macOS, NoSanta: c.noSanta,
				Seed: seedFile(t), NoBrowserPolicy: true})
			if err != nil {
				t.Fatal(err)
			}
			steps := santaSteps(plan)
			switch {
			case c.step == "" && len(steps) > 0:
				t.Fatalf("Santa step where none belongs: %v", steps)
			case c.step != "" && (len(steps) != 1 || steps[0] != c.step):
				t.Fatalf("steps %v, want %q", steps, c.step)
			}
			if c.note != "" && notesWith(plan, c.note) == "" {
				t.Fatalf("no note with %q:\n%s", c.note, strings.Join(plan.Notes, "\n"))
			}
			if c.note == "" && notesWith(plan, "Santa") != "" {
				t.Fatalf("a Santa note where none belongs: %s", notesWith(plan, "Santa"))
			}
		})
	}
}

func TestAnUnreadableSantaIsLeftAlone(t *testing.T) {
	if _, err := os.Stat("/usr/bin/plutil"); err != nil {
		t.Skip("needs plutil")
	}
	root, from := macWithSanta(t, "x", true)
	_ = os.WriteFile(filepath.Join(root, santa.App, "Contents", "Info.plist"), []byte("broken"), 0o644)
	plan, err := Install(Options{GOOS: "darwin", Root: root, From: from, MacOS: "14.6", Seed: seedFile(t), NoBrowserPolicy: true})
	if err != nil {
		t.Fatal(err)
	}
	if steps := santaSteps(plan); len(steps) > 0 {
		t.Fatalf("installed over a Santa of unknown version: %v", steps)
	}
	if notesWith(plan, "cannot be read") == "" {
		t.Fatalf("notes: %v", plan.Notes)
	}
}

func TestSantaStepComesAfterTheServiceAndMayFail(t *testing.T) {
	root, from := macWithSanta(t, "", true)
	o := Options{GOOS: "darwin", Root: root, From: from, MacOS: "14.6", Seed: seedFile(t), NoBrowserPolicy: true}
	plan, err := Install(o)
	if err != nil {
		t.Fatal(err)
	}
	waited := false
	for _, s := range plan.Steps {
		if strings.HasPrefix(s.Title, "Wait until the service answers") {
			waited = true
		}
		if strings.Contains(s.Title, "Santa") {
			if !waited {
				t.Fatal("Santa comes before the DNS protection is running")
			}
			if !s.MayFail || s.Func == nil || !strings.Contains(s.FuncNote, "signatur") {
				t.Fatalf("Santa must be checked first and must not stop the installation: %+v", s)
			}
		}
	}
	// In a staging folder nothing runs, so no installer either.
	var out bytes.Buffer
	if err := Run(plan, o, &out); err != nil {
		t.Fatalf("%v\n%s", err, out.String())
	}
	if !strings.Contains(out.String(), "Santa") || !strings.Contains(out.String(), "test folder: skipped") {
		t.Fatalf("output:\n%s", out.String())
	}
}

func TestNoSantaOnLinuxOrWindows(t *testing.T) {
	for goos, names := range map[string][]string{"linux": {"extrablocker", "extrablockerd"}, "windows": {"extrablocker.exe", "extrablockerd.exe"}} {
		from := fakeRelease(t, names...)
		_ = os.WriteFile(filepath.Join(from, santa.Pinned().File), []byte("pkg"), 0o644)
		plan, err := Install(Options{GOOS: goos, From: from, NoBrowserPolicy: true})
		if err != nil {
			t.Fatal(err)
		}
		if steps := santaSteps(plan); len(steps) > 0 || notesWith(plan, "Santa") != "" {
			t.Errorf("%s: %v %v", goos, steps, plan.Notes)
		}
	}
}

func TestUninstallLeavesSantaButSaysSo(t *testing.T) {
	root, _ := macWithSanta(t, "2026.10", false)
	plan, err := Uninstall(Options{GOOS: "darwin", Root: root}, func() error { return nil })
	if err != nil {
		t.Fatal(err)
	}
	if notesWith(plan, "Santa stays") == "" {
		t.Fatalf("notes: %v", plan.Notes)
	}
	for _, s := range plan.Steps {
		if strings.Contains(s.Path, "Santa.app") {
			t.Fatalf("uninstalling ExtraBlocker removes Santa: %+v", s)
		}
	}
}

// The Mac package installs Santa itself, before its postinstall runs the Go
// installer: the postinstall must leave Santa out, or one installer would start
// another.
func TestPackagePostinstallLeavesSantaOut(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "packaging", "macos", "scripts", "postinstall"))
	if err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(string(data), "install --from \"$DIR\" --yes --no-santa") {
		t.Fatalf("postinstall:\n%s", data)
	}
}

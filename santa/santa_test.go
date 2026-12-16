package santa

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"io/fs"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestPinIsComplete(t *testing.T) {
	r := Pinned()
	if r.Version == "" || r.File == "" || r.URL == "" || len(r.SHA256) != 64 || r.Size <= 0 || r.Team == "" || r.MacOS == "" {
		t.Fatalf("santa.txt is missing something: %+v", r)
	}
	if r.File != "santa-"+r.Version+".pkg" || !strings.HasSuffix(r.URL, "/"+r.Version+"/"+r.File) {
		t.Fatalf("file and URL do not name version %s: %s %s", r.Version, r.File, r.URL)
	}
	if !strings.HasPrefix(r.URL, "https://github.com/northpolesec/santa/releases/download/") {
		t.Fatalf("not North Pole Security's releases: %s", r.URL)
	}
}

// build.sh reads santa.txt with sed. It must find the same values.
func TestBuildScriptReadsThePin(t *testing.T) {
	if _, err := exec.LookPath("sed"); err != nil {
		t.Skip("no sed")
	}
	r := Pinned()
	for key, want := range map[string]string{"version": r.Version, "file": r.File, "url": r.URL, "sha256": r.SHA256, "team": r.Team, "macos": r.MacOS} {
		out, err := exec.Command("sh", "-c", `sed -n "s/^$1 //p" santa.txt`, "sh", key).Output()
		if err != nil || strings.TrimSpace(string(out)) != want {
			t.Errorf("sed %s: %q, want %q (%v)", key, out, want, err)
		}
	}
}

func TestCompareVersions(t *testing.T) {
	for _, c := range []struct {
		a, b string
		want int
	}{
		{"2026.10", "2026.9", 1}, {"2026.9", "2026.10", -1}, {"2026.10", "2026.10", 0},
		{"2026.10", "2026.10.0", 0}, {"2026.10.263", "2026.10", 1}, {"2025.12", "2026.1", -1},
		{"14.6", "14.0", 1}, {"13.7.4", "14.0", -1}, {"15.0", "14.0", 1}, {"14", "14.0", 0},
	} {
		if got := CompareVersions(c.a, c.b); got != c.want {
			t.Errorf("CompareVersions(%q, %q) = %d, want %d", c.a, c.b, got, c.want)
		}
	}
}

const goodSignature = `Package "santa-2026.10.pkg":
   Status: signed by a developer certificate issued by Apple for distribution
   Notarization: trusted by the Apple notary service
   Signed with a trusted timestamp on: 2026-11-16 21:05:49 +0000
   Certificate Chain:
    1. Developer ID Installer: North Pole Security, Inc. (ZMCG7MLDV9)
       Expires: 2031-09-17 00:00:00 +0000
    2. Developer ID Certification Authority
    3. Apple Root CA
`

func TestSignedBy(t *testing.T) {
	if err := SignedBy(goodSignature, "ZMCG7MLDV9"); err != nil {
		t.Fatalf("North Pole's own package refused: %v", err)
	}
	refused := map[string]string{
		"another team":     strings.Replace(goodSignature, "(ZMCG7MLDV9)", "(EQHXZ8M8AV)", 1),
		"an app cert":      strings.Replace(goodSignature, "Developer ID Installer:", "Developer ID Application:", 1),
		"self signed":      strings.Replace(goodSignature, "signed by a developer certificate issued by Apple for distribution", "signed by untrusted certificate", 1),
		"no signature":     "Package \"x.pkg\":\n   Status: no signature\n",
		"team only in CA":  strings.Replace(goodSignature, "1. Developer ID Installer: North Pole Security, Inc. (ZMCG7MLDV9)", "1. Developer ID Installer: Someone (AAAAAAAAAA)", 1) + "    4. (ZMCG7MLDV9)\n",
		"team as a prefix": strings.Replace(goodSignature, "(ZMCG7MLDV9)", "(ZMCG7MLDV9) x", 1),
	}
	for name, out := range refused {
		if err := SignedBy(out, "ZMCG7MLDV9"); err == nil {
			t.Errorf("%s: accepted", name)
		}
	}
}

func TestVerifyChecksTheFileFirst(t *testing.T) {
	dir := t.TempDir()
	path := filepath.Join(dir, "santa-2026.10.pkg")
	if err := os.WriteFile(path, []byte("not santa"), 0o644); err != nil {
		t.Fatal(err)
	}
	called := false
	old := checkSignature
	checkSignature = func(string) (string, error) { called = true; return goodSignature, nil }
	defer func() { checkSignature = old }()
	err := Verify(path, Pinned())
	if err == nil || !strings.Contains(err.Error(), "checksum") {
		t.Fatalf("a different file passed: %v", err)
	}
	if called {
		t.Fatal("the signature was read although the checksum did not match")
	}
	// With the right checksum, the signature decides.
	r := Pinned()
	sum := sha256.Sum256([]byte("not santa"))
	r.SHA256 = hex.EncodeToString(sum[:])
	checkSignature = func(string) (string, error) {
		return strings.Replace(goodSignature, "ZMCG7MLDV9", "AAAAAAAAAA", 1), nil
	}
	if err := Verify(path, r); err == nil {
		t.Fatal("a package signed by someone else passed")
	}
	checkSignature = func(string) (string, error) { return goodSignature, nil }
	if err := Verify(path, r); err != nil {
		t.Fatalf("the right file with the right signature failed: %v", err)
	}
}

// The real package, when build.sh has downloaded it: the checksum and pkgutil's
// own output must pass.
func TestVerifyTheRealPackage(t *testing.T) {
	r := Pinned()
	path := filepath.Join("..", "build", "santa", r.File)
	if _, err := os.Stat(path); err != nil {
		t.Skip("build.sh has not downloaded " + r.File)
	}
	if runtime.GOOS != "darwin" {
		t.Skip("pkgutil is macOS only")
	}
	if err := Verify(path, r); err != nil {
		t.Fatal(err)
	}
}

func TestStatus(t *testing.T) {
	oldStat := Stat
	defer func() { Stat = oldStat }()
	Stat = func(string) (fs.FileInfo, error) { return nil, fs.ErrNotExist }
	if got := Status(nil); got.State != Missing {
		t.Fatalf("no santactl: %+v", got)
	}
	Stat = func(string) (fs.FileInfo, error) { return nil, nil }
	answers := map[string]Info{
		`{"daemon":{"driver_connected":true,"mode":"Monitor","log_type":"file"},"database":{"binary_rules":0}}`: {Running, "Monitor"},
		`{"daemon":{"mode":"Lockdown"}}`:                            {Running, "Lockdown"},
		`{"daemon":{"mode":"null"}}`:                                {Running, ""},
		"warning: something\n{\"daemon\":{\"mode\":\"Monitor\"}}\n": {Running, "Monitor"},
		`{"database":{}}`:                                           {Inactive, ""},
		"An error occurred communicating with the Santa daemon. Check to make sure it is running.": {Inactive, ""},
		"": {Inactive, ""},
	}
	for out, want := range answers {
		run := func(time.Duration, string, ...string) (string, error) { return out, nil }
		if got := Status(run); got != want {
			t.Errorf("%q: %+v, want %+v", out, got, want)
		}
	}
	fails := func(time.Duration, string, ...string) (string, error) {
		return `{"daemon":{"mode":"Monitor"}}`, errors.New("exit status 1")
	}
	if got := Status(fails); got.State != Inactive {
		t.Fatalf("a failing santactl counts as running: %+v", got)
	}
}

func TestInstalledReadsTheAppVersion(t *testing.T) {
	if _, err := os.Stat("/usr/bin/plutil"); err != nil {
		t.Skip("no plutil")
	}
	root := t.TempDir()
	if v, present := Installed(root); present || v != "" {
		t.Fatalf("nothing there: %q %v", v, present)
	}
	contents := filepath.Join(root, App, "Contents")
	if err := os.MkdirAll(contents, 0o755); err != nil {
		t.Fatal(err)
	}
	plist := `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict><key>CFBundleShortVersionString</key><string>2026.9</string></dict></plist>`
	if err := os.WriteFile(filepath.Join(contents, "Info.plist"), []byte(plist), 0o644); err != nil {
		t.Fatal(err)
	}
	if v, present := Installed(root); !present || v != "2026.9" {
		t.Fatalf("got %q %v", v, present)
	}
	if err := os.WriteFile(filepath.Join(contents, "Info.plist"), []byte("broken"), 0o644); err != nil {
		t.Fatal(err)
	}
	if v, present := Installed(root); !present || v != "" {
		t.Fatalf("an unreadable Santa must count as present with no version: %q %v", v, present)
	}
}

func TestExecGivesUp(t *testing.T) {
	if runtime.GOOS == "windows" {
		t.Skip("no sleep")
	}
	start := time.Now()
	if _, err := Exec(200*time.Millisecond, "/bin/sleep", "5"); err == nil {
		t.Fatal("no error after the time limit")
	}
	if time.Since(start) > 2*time.Second {
		t.Fatal("did not give up in time")
	}
}

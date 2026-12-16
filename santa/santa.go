// Package santa is what ExtraBlocker knows about Santa, North Pole Security's binary
// authorization system for macOS, which stops the apps in the lists from starting.
//
// The Mac package carries one pinned Santa release (santa.txt). This package checks
// that file before it is installed, compares versions so a newer Santa is never
// replaced by an older one, and asks Santa whether it runs. ExtraBlocker only adds and
// removes block rules. It never changes Santa's mode: Lockdown would stop every app
// that has no allow rule, which would break the computer during the day.
package santa

import (
	"context"
	"crypto/sha256"
	_ "embed"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strconv"
	"strings"
	"time"
)

// Ctl is Santa's command, a link its installer makes.
const Ctl = "/usr/local/bin/santactl"

// App is where Santa's installer puts the app.
const App = "/Applications/Santa.app"

//go:embed santa.txt
var pinText string

// Release is the Santa release the Mac package carries.
type Release struct {
	Version string // 2026.10
	File    string // santa-2026.10.pkg
	URL     string
	SHA256  string
	Size    int64
	Team    string // North Pole Security's team ID
	MacOS   string // the oldest macOS it runs on
}

// Pinned is the release in santa.txt, which build.sh reads too.
func Pinned() Release {
	var r Release
	for _, line := range strings.Split(pinText, "\n") {
		line = strings.TrimSpace(line)
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		k, v, _ := strings.Cut(line, " ")
		v = strings.TrimSpace(v)
		switch k {
		case "version":
			r.Version = v
		case "file":
			r.File = v
		case "url":
			r.URL = v
		case "sha256":
			r.SHA256 = strings.ToLower(v)
		case "size":
			r.Size, _ = strconv.ParseInt(v, 10, 64)
		case "team":
			r.Team = v
		case "macos":
			r.MacOS = v
		}
	}
	return r
}

// CompareVersions compares dotted version numbers such as 2026.10 and 2026.9: -1, 0
// or 1. Missing parts count as 0, so 2026.10 equals 2026.10.0.
func CompareVersions(a, b string) int {
	pa, pb := strings.Split(a, "."), strings.Split(b, ".")
	for i := 0; i < len(pa) || i < len(pb); i++ {
		var x, y int
		if i < len(pa) {
			x, _ = strconv.Atoi(strings.TrimSpace(pa[i]))
		}
		if i < len(pb) {
			y, _ = strconv.Atoi(strings.TrimSpace(pb[i]))
		}
		switch {
		case x < y:
			return -1
		case x > y:
			return 1
		}
	}
	return 0
}

// Installed reports the version of Santa in /Applications, under root when root is
// a staging folder. present is true when the app is there, even if its version
// cannot be read (version is then empty).
func Installed(root string) (version string, present bool) {
	plist := filepath.Join(root, App, "Contents", "Info.plist")
	if _, err := os.Stat(plist); err != nil {
		return "", false
	}
	out, err := exec.Command("/usr/bin/plutil", "-extract", "CFBundleShortVersionString", "raw", "-o", "-", plist).Output()
	if err != nil {
		return "", true
	}
	return strings.TrimSpace(string(out)), true
}

// MacOSVersion is this Mac's version, such as 14.6, or empty elsewhere.
func MacOSVersion() string {
	out, err := exec.Command("/usr/bin/sw_vers", "-productVersion").Output()
	if err != nil {
		return ""
	}
	return strings.TrimSpace(string(out))
}

// checkSignature runs pkgutil. Tests stand in for it.
var checkSignature = func(path string) (string, error) {
	out, err := exec.Command("/usr/sbin/pkgutil", "--check-signature", path).CombinedOutput()
	return string(out), err
}

// Verify checks a Santa package against the release: exactly that file, signed by
// North Pole Security with a certificate Apple issued for distribution.
func Verify(path string, r Release) error {
	f, err := os.Open(path)
	if err != nil {
		return err
	}
	defer f.Close()
	h := sha256.New()
	if _, err := io.Copy(h, f); err != nil {
		return err
	}
	if got := hex.EncodeToString(h.Sum(nil)); got != r.SHA256 {
		return fmt.Errorf("the checksum of %s does not match (%s, expected %s)", filepath.Base(path), got, r.SHA256)
	}
	out, err := checkSignature(path)
	if err != nil {
		return fmt.Errorf("the signature could not be read: %s", firstLine(out, err))
	}
	return SignedBy(out, r.Team)
}

// SignedBy reads `pkgutil --check-signature` and accepts only a package whose first
// certificate is a Developer ID Installer certificate of the team.
func SignedBy(out, team string) error {
	if !strings.Contains(out, "Status: signed by a developer certificate issued by Apple for distribution") {
		return errors.New("the package is not signed with a certificate Apple issued")
	}
	for _, line := range strings.Split(out, "\n") {
		line = strings.TrimSpace(line)
		if !strings.HasPrefix(line, "1. ") {
			continue
		}
		name := strings.TrimPrefix(line, "1. ")
		if strings.HasPrefix(name, "Developer ID Installer: ") && strings.HasSuffix(name, "("+team+")") {
			return nil
		}
		return fmt.Errorf("signerat av fel utvecklare: %s", name)
	}
	return errors.New("found no certificate in the signature")
}

// States of Santa.
const (
	Missing  = "missing"  // not installed
	Inactive = "inactive" // installed, but the daemon does not answer: the system
	// extension or Full Disk Access is not approved yet, or it is starting
	Running = "running"
)

// Info is what Santa is doing now.
type Info struct {
	State string
	Mode  string // Monitor or Lockdown, when running
}

// Runner runs a command with a time limit. Tests stand in for it.
type Runner func(timeout time.Duration, name string, args ...string) (string, error)

// Stat stands in for os.Stat in tests.
var Stat = os.Stat

// Status asks Santa whether it runs. It needs no administrator rights.
func Status(run Runner) Info {
	if _, err := Stat(Ctl); err != nil {
		return Info{State: Missing}
	}
	out, err := run(10*time.Second, Ctl, "status", "--json")
	if err != nil {
		return Info{State: Inactive}
	}
	mode, ok := daemonMode(out)
	if !ok {
		return Info{State: Inactive}
	}
	return Info{State: Running, Mode: mode}
}

// daemonMode reads `santactl status --json`. ok means the daemon answered.
func daemonMode(out string) (string, bool) {
	start := strings.Index(out, "{")
	if start < 0 {
		return "", false
	}
	var v struct {
		Daemon *struct {
			Mode string `json:"mode"`
		} `json:"daemon"`
	}
	if err := json.NewDecoder(strings.NewReader(out[start:])).Decode(&v); err != nil || v.Daemon == nil {
		return "", false
	}
	if v.Daemon.Mode == "null" {
		return "", true
	}
	return v.Daemon.Mode, true
}

// Exec runs a command with a time limit and a plain environment. The command is
// killed when the time is up, and a child it left holding the output cannot keep
// Exec waiting either.
func Exec(timeout time.Duration, name string, args ...string) (string, error) {
	ctx, cancel := context.WithTimeout(context.Background(), timeout)
	defer cancel()
	cmd := exec.CommandContext(ctx, name, args...)
	cmd.Env = []string{"PATH=/usr/bin:/bin:/usr/sbin:/sbin", "LANG=C", "LC_ALL=C"}
	cmd.WaitDelay = time.Second
	out, err := cmd.CombinedOutput()
	if ctx.Err() != nil {
		return "", fmt.Errorf("%s did not answer within %v", filepath.Base(name), timeout)
	}
	return string(out), err
}

func firstLine(out string, err error) string {
	for _, l := range strings.Split(out, "\n") {
		if strings.TrimSpace(l) != "" {
			return strings.TrimSpace(l)
		}
	}
	if err != nil {
		return err.Error()
	}
	return ""
}

// Package service is the root service behind the command and the app: it owns the
// policy, answers on a local socket and enforces changes.
//
// Trust: the socket is open to every local user, so nothing a client says is taken
// on faith. Every policy is validated and every change is classified here. Changes
// that need the padlock are accepted only while an unlock file exists that only an
// administrator can write (`sudo extrablocker unlock` writes it, the app asks the system
// for an administrator to run that). The file is trusted only when root owns it and
// nobody else can write it or its folder.
//
// Enforcement goes through an Enforcer. The Go engine (engine.go) runs ExtraBlocker's
// own resolver and points the system's DNS at it. On a Mac that still has the Python
// controller, the controller engine hands the policy to `extra-block import` instead,
// which keeps DNS handling exactly as before. config.json in the service folder picks.
package service

import (
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"extrablocker/core"
	"extrablocker/locale/lang"
	"extrablocker/resolver"
)

// Paths for each system.
type Paths struct {
	Dir     string // root-owned folder
	Policy  string
	Config  string // config.json: engine and resolver settings
	Export  string // Cold Turkey format, for the controller
	Unlock  string // written by an administrator, read by the service
	Santa   string // Santa rules the service has applied
	Socket  string
	Program string // the controller (macOS)
}

func PathsFor(goos string) Paths {
	slash := func(dir, name string) string { return dir + "/" + name }
	switch goos {
	case "darwin":
		p := pathsIn("/Library/Application Support/ExtraBlocker/app", slash)
		p.Socket, p.Program = "/var/run/se.extrablocker.appd.sock", "/usr/local/bin/extra-block"
		return p
	case "windows":
		return pathsIn(`C:\ProgramData\ExtraBlocker`, func(dir, name string) string { return dir + `\` + name })
	default:
		p := pathsIn("/var/lib/extrablocker", slash)
		p.Socket = "/run/extrablocker.sock"
		return p
	}
}

// PathsUnder puts everything in one folder, for trying the service out as an ordinary
// user (extrablockerd run --dev DIR). Nothing outside the folder is touched.
func PathsUnder(dir string) Paths {
	return pathsIn(dir, func(dir, name string) string { return filepath.Join(dir, name) })
}

func pathsIn(dir string, join func(dir, name string) string) Paths {
	j := func(name string) string { return join(dir, name) }
	return Paths{Dir: dir, Policy: j("policy.json"), Config: j("config.json"), Export: j("export.ctbbl"),
		Unlock: j("unlocked-until"), Santa: j("santa-applied.json"), Socket: j("extrablocker.sock")}
}

func DefaultPaths() Paths { return PathsFor(runtime.GOOS) }

// UnlockMinutes is how long the padlock stays open.
const UnlockMinutes = 15

type unlockFile struct {
	Until time.Time `json:"until"`
}

// WriteUnlock opens the padlock until now+d. Only an administrator can write the file.
func WriteUnlock(p Paths, d time.Duration) (time.Time, error) {
	if d > UnlockMinutes*time.Minute {
		d = UnlockMinutes * time.Minute
	}
	until := time.Now().Add(d)
	data, _ := json.Marshal(unlockFile{Until: until})
	if err := os.MkdirAll(p.Dir, 0o755); err != nil {
		return time.Time{}, err
	}
	tmp := p.Unlock + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return time.Time{}, errors.New(lang.T("store.unlockFailed", "error", err.Error()))
	}
	return until, os.Rename(tmp, p.Unlock)
}

func ClearUnlock(p Paths) error {
	err := os.Remove(p.Unlock)
	if errors.Is(err, os.ErrNotExist) {
		return nil
	}
	return err
}

// ReadUnlock returns when the padlock closes, if the file is present, trusted and current.
func ReadUnlock(p Paths, trusted func(string) bool) (time.Time, bool) {
	data, err := os.ReadFile(p.Unlock)
	if err != nil || !trusted(p.Unlock) {
		return time.Time{}, false
	}
	var u unlockFile
	if json.Unmarshal(data, &u) != nil {
		return time.Time{}, false
	}
	// A time further ahead than the longest unlock is not believed.
	if time.Now().After(u.Until) || time.Until(u.Until) > UnlockMinutes*time.Minute+time.Minute {
		return time.Time{}, false
	}
	return u.Until, true
}

// Trusted reports whether only an administrator could have written path: root owns
// it and its folder, and neither is writable by anyone else. (Windows relies on the
// folder's permissions, set when installing.)
func Trusted(path string) bool { return TrustedBy(0)(path) }

// TrustedBy is Trusted for another owner. Only dev mode uses it, with the person's own
// account: there the service runs as that person and protects nothing.
func TrustedBy(uid int) func(string) bool {
	return func(path string) bool {
		if runtime.GOOS == "windows" {
			return true
		}
		for _, p := range []string{path, filepath.Dir(path)} {
			info, err := os.Lstat(p)
			if err != nil || info.Mode()&os.ModeSymlink != 0 || info.Mode().Perm()&0o022 != 0 || !ownedBy(info, uid) {
				return false
			}
		}
		return true
	}
}

// Requests and responses: the same JSON as the Swift app's protocol, plus unlock.

type Request struct {
	Op     string       `json:"op"`
	Policy *core.Policy `json:"policy,omitempty"`
}

type Status struct {
	ResolverAnswering bool   `json:"resolverAnswering"`
	ServicesLine      string `json:"servicesLine"` // "N av M" (or the controller's "N of M")
	RulesInSync       bool   `json:"rulesInSync"`
	Raw               string `json:"raw"`
	// Set by the Go engine.
	Engine     string          `json:"engine,omitempty"` // "go", "go-dev" or "controller"
	Stats      *resolver.Stats `json:"stats,omitempty"`
	Listening  []string        `json:"listening,omitempty"`
	NetworkDNS []string        `json:"networkDNS,omitempty"`
	Problems   []string        `json:"problems,omitempty"`
}

type Response struct {
	OK            bool         `json:"ok"`
	Error         string       `json:"error,omitempty"`
	Reasons       []string     `json:"reasons,omitempty"`
	Policy        *core.Policy `json:"policy,omitempty"`
	Status        *Status      `json:"status,omitempty"`
	Output        string       `json:"output,omitempty"`
	Unlocked      bool         `json:"unlocked,omitempty"`
	UnlockedUntil *time.Time   `json:"unlockedUntil,omitempty"`
}

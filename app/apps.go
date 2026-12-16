package main

// A list's apps (Apps) and the apps on this Mac to add from ("On this computer"). Apps from
// Homebrew are in homebrew.go.

import (
	"cmp"
	"errors"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"slices"
	"sort"
	"strings"

	"extrablocker/core"
)

type AppItem struct {
	Key, Name, Detail string
	Cask              string // the Homebrew name, when added from Homebrew
	Icon              string // what AppIcon needs to find the icon
	Robust            bool
}

func appItem(ap core.AppRule) AppItem {
	detail, robust := kindDetail(ap.Kind, ap.TeamID), ap.Robust()
	if ap.Protected() {
		detail, robust = T("app.protected"), false
	}
	// Icon is what AppIcon needs: the app's path, or else its bundle ID or name.
	return AppItem{Key: ap.Key(), Name: ap.Name, Detail: detail, Icon: cmp.Or(ap.Path, ap.BundleID, ap.Name), Cask: ap.Cask, Robust: robust}
}

// kindDetail says what an app's rule holds on to, for the app lists.
func kindDetail(kind core.AppKind, teamID string) string {
	switch kind {
	case core.KindTeamID:
		return T("app.team", "team", teamID)
	case core.KindPath:
		return T("app.path")
	case core.KindPlatform:
		return "Apple"
	case core.KindUnsigned:
		return T("app.unsigned")
	}
	return T("app.signed", "team", teamID)
}

// Candidate is an app on this Mac that can be added to a list.
type Candidate struct {
	Name, Path, TeamID, BundleID, Kind, Detail string
}

func (a *App) AddApp(id string, c Candidate) Result {
	rule := core.AppRule{ID: core.NewID(), Name: c.Name, TeamID: c.TeamID, BundleID: c.BundleID, Path: c.Path, Kind: core.AppKind(c.Kind)}
	return a.addAppRule(id, rule, T("msg.appAdded", "name", c.Name))
}

// addAppRule adds an app to a list, from the computer or from Homebrew. The apps a
// person needs to get the computer back are never added.
func (a *App) addAppRule(id string, rule core.AppRule, ok string) Result {
	if rule.Protected() {
		return Result{Message: T("msg.appProtected", "name", appName(rule.BundleID))}
	}
	return a.changeList(id, func(l *core.List) error {
		if slices.ContainsFunc(l.Apps, func(ap core.AppRule) bool { return ap.Key() == rule.Key() }) {
			return errors.New(T("msg.exists", "name", rule.Name))
		}
		l.Apps = append(l.Apps, rule)
		return nil
	}, ok)
}

func (a *App) RemoveApp(id, key string) Result {
	return a.changeList(id, func(l *core.List) error {
		if i := slices.IndexFunc(l.Apps, func(ap core.AppRule) bool { return ap.Key() == key }); i >= 0 {
			l.Apps = slices.Delete(l.Apps, i, i+1)
		}
		return nil
	}, T("msg.appRemoved"))
}

// InstalledApps lists apps on this Mac with their signatures (read-only). They are
// read once, and their details are written in the language in use each time.
func (a *App) InstalledApps() []Candidate {
	a.mu.Lock()
	cached := a.apps
	a.mu.Unlock()
	if cached != nil {
		out := slices.Clone(cached)
		for i := range out {
			out[i].Detail = kindDetail(core.AppKind(out[i].Kind), out[i].TeamID)
		}
		return out
	}
	out := []Candidate{}
	if runtime.GOOS == "darwin" {
		for _, dir := range appFolders() {
			entries, err := os.ReadDir(dir)
			if err != nil {
				continue
			}
			for _, e := range entries {
				// Names starting with a dot are hidden helpers, not apps a person opens.
				if strings.HasSuffix(e.Name(), ".app") && !strings.HasPrefix(e.Name(), ".") {
					out = append(out, candidateAt(filepath.Join(dir, e.Name())))
				}
			}
		}
	}
	sort.Slice(out, func(i, j int) bool { return strings.ToLower(out[i].Name) < strings.ToLower(out[j].Name) })
	a.mu.Lock()
	a.apps = out
	a.mu.Unlock()
	return out
}

// appFolders are where a Mac keeps the apps a person opens, CrossOver's bottles too.
func appFolders() []string {
	home, _ := os.UserHomeDir()
	dirs := []string{"/Applications", "/Applications/Utilities", filepath.Join(home, "Applications")}
	crossover := filepath.Join(home, "Applications", "CrossOver")
	if bottles, err := os.ReadDir(crossover); err == nil {
		for _, b := range bottles {
			dirs = append(dirs, filepath.Join(crossover, b.Name()))
		}
	}
	return dirs
}

// candidateAt reads what a block rule for the app at path needs. An app in CrossOver
// runs as Wine, so it can only be held by its path.
func candidateAt(path string) Candidate {
	c := Candidate{Name: strings.TrimSuffix(filepath.Base(path), ".app"), Path: path}
	kind := core.KindPath
	if !strings.Contains(path, "/CrossOver/") {
		sig := readSignature(path)
		c.BundleID, c.TeamID = sig.bundleID, sig.teamID
		switch {
		case sig.apple && sig.bundleID != "":
			kind = core.KindPlatform
		case sig.teamID != "" && sig.bundleID != "":
			kind = core.KindSigningID
		default:
			kind = core.KindUnsigned
		}
	}
	c.Kind, c.Detail = string(kind), kindDetail(kind, c.TeamID)
	return c
}

// signature is what codesign says about an app.
type signature struct {
	bundleID, teamID string
	apple            bool // signed by Apple as one of its own apps
}

func readSignature(app string) signature {
	var sig signature
	out, _ := exec.Command("/usr/bin/codesign", "-dv", "--verbose=2", app).CombinedOutput()
	for _, line := range strings.Split(string(out), "\n") {
		if v, ok := strings.CutPrefix(line, "Identifier="); ok {
			sig.bundleID = v
		}
		if v, ok := strings.CutPrefix(line, "TeamIdentifier="); ok && v != "not set" {
			sig.teamID = v
		}
		// Apple's own apps are signed by Apple ("Software Signing") and carry no
		// team ID. Santa knows them by "platform:" and bundle ID.
		if line == "Authority=Software Signing" {
			sig.apple = true
		}
	}
	return sig
}

// appName is the name of an app that is never blocked, as macOS shows it in the
// person's language.
func appName(bundleID string) string {
	if s := T("appName." + bundleID); s != "appName."+bundleID {
		return s
	}
	return core.ProtectedApps[bundleID]
}

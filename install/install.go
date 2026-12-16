// Package install puts ExtraBlocker on a computer and takes it off again, on macOS,
// Linux and Windows.
//
// Everything is a Plan first: the files it will write and the commands it will run,
// shown before anything happens. With Options.Root set, the plan is carried out inside
// that folder instead and no command runs, so it can be reviewed and tested without
// touching the computer.
package install

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"io/fs"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"time"

	"extrablocker/admin"
	"extrablocker/core"
	"extrablocker/locale/lang"
	"extrablocker/protect"
	"extrablocker/santa"
	"extrablocker/service"
)

type Options struct {
	GOOS string
	// Root is a staging folder. Empty means this computer.
	Root string
	// From is the folder with the programs (extrablocker and extrablockerd, plain or with
	// -<os>-<arch>), and on macOS optionally "Extra Blocker.app".
	From string
	// Engine is "go" or "controller". Empty: go.
	Engine string
	// Seed is a Cold Turkey export to start from when there is no policy yet. Empty:
	// the Python controller's imported export if there is one, otherwise the default
	// list (core.DefaultList) and the DNS services list.
	Seed string
	// Purge removes the policy too when uninstalling.
	Purge bool
	// NoBrowserPolicy leaves the browsers' secure DNS setting alone.
	NoBrowserPolicy bool
	// NoSanta leaves Santa out on macOS (the Mac package installs it itself).
	NoSanta bool
	// MacOS is the macOS version to plan for. Empty: this Mac's.
	MacOS string
}

type Step struct {
	Title   string
	Path    string // file or folder to create
	Content []byte // file content
	Copy    string // a file or folder to copy to Path instead
	Dir     bool   // Path is a folder
	Mode    fs.FileMode
	Remove  bool // remove Path
	Command []string
	// Keep going when the command fails (stopping something that may not run).
	MayFail bool
	// Func is work done in this program (recovery, waiting for the service).
	Func     func() error
	FuncNote string
}

type Plan struct {
	OS    string
	Title string
	Steps []Step
	Notes []string
}

// Paths for each system.
type layout struct {
	bin, cli, daemon, app string
	appFrom               string // the app's name in the release folder
	shortcut              string // Windows: Start menu shortcut
	desktop, icon         string // Linux: menu entry and icon
	paths                 service.Paths
}

func layoutFor(goos string) layout {
	p := service.PathsFor(goos)
	switch goos {
	case "windows":
		bin := `C:\Program Files\ExtraBlocker`
		return layout{bin: bin, cli: bin + `\extrablocker.exe`, daemon: bin + `\extrablockerd.exe`, paths: p,
			app: bin + `\Extra Blocker.exe`, appFrom: "Extra Blocker.exe",
			shortcut: `C:\ProgramData\Microsoft\Windows\Start Menu\Programs\Extra Blocker.lnk`}
	case "darwin":
		return layout{bin: "/usr/local/bin", cli: "/usr/local/bin/extrablocker", daemon: "/usr/local/bin/extrablockerd",
			app: "/Applications/Extra Blocker.app", appFrom: "Extra Blocker.app", paths: p}
	default:
		return layout{bin: "/usr/local/bin", cli: "/usr/local/bin/extrablocker", daemon: "/usr/local/bin/extrablockerd", paths: p,
			app: "/usr/local/bin/extrablocker-app", appFrom: "extrablocker-app",
			desktop: "/usr/share/applications/extrablocker.desktop", icon: "/usr/share/icons/hicolor/256x256/apps/extrablocker.png"}
	}
}

const (
	pythonController = "/usr/local/bin/extra-block"
	pythonSource     = "/Library/Application Support/ExtraBlock/source.ctbbl"
	pythonAdditions  = "/Library/Application Support/ExtraBlock/additions.json"
	disabledMarker   = "disabled-python-controller"
)

var pythonJobs = []string{"com.extra-block.controller", "com.extra-block.dnsmasq"}

// findProgram looks for name, or name-<os>-<arch>, in dir.
func findProgram(dir, name, goos string) (string, error) {
	ext := ""
	if goos == "windows" {
		ext = ".exe"
	}
	arch := runtime.GOARCH
	for _, n := range []string{name + ext, fmt.Sprintf("%s-%s-%s%s", name, goos, arch, ext)} {
		p := filepath.Join(dir, n)
		if info, err := os.Stat(p); err == nil && !info.IsDir() {
			return p, nil
		}
	}
	return "", errors.New(lang.T("install.err.notFound", "name", name, "folder", dir))
}

// Install makes the installation plan.
func Install(o Options) (Plan, error) {
	if o.GOOS == "" {
		o.GOOS = runtime.GOOS
	}
	if o.Engine == "" {
		o.Engine = "go"
	}
	if o.Engine != "go" && o.Engine != "controller" {
		return Plan{}, errors.New(lang.T("install.err.engine", "engine", o.Engine))
	}
	if o.Engine == "controller" && o.GOOS != "darwin" {
		return Plan{}, errors.New(lang.T("install.err.controllerMac"))
	}
	cli, err := findProgram(o.From, "extrablocker", o.GOOS)
	if err != nil {
		return Plan{}, err
	}
	daemon, err := findProgram(o.From, "extrablockerd", o.GOOS)
	if err != nil {
		return Plan{}, err
	}
	l := layoutFor(o.GOOS)
	plan := Plan{OS: o.GOOS, Title: lang.T("install.title")}
	add := func(s Step) { plan.Steps = append(plan.Steps, s) }

	if o.GOOS != "windows" {
		add(Step{Title: lang.T("install.step.binSafe", "folder", l.bin),
			Func: func() error { return rootOnly(o.Root, l.bin) }, FuncNote: lang.T("install.note.rootOwned")})
	} else {
		add(Step{Title: lang.T("install.step.programFolder"), Path: l.bin, Dir: true, Mode: 0o755})
	}
	add(Step{Title: lang.T("install.step.copyCommand"), Path: l.cli, Copy: cli, Mode: 0o755})
	add(Step{Title: lang.T("install.step.copyService"), Path: l.daemon, Copy: daemon, Mode: 0o755})
	if app := filepath.Join(o.From, l.appFrom); l.appFrom != "" && exists(app) {
		add(Step{Title: lang.T("install.step.copyApp"), Path: l.app, Copy: app, Mode: 0o755})
		switch o.GOOS {
		case "windows":
			add(Step{Title: lang.T("install.step.startMenu"), Command: []string{"powershell.exe", "-NoProfile", "-Command",
				"$s = (New-Object -ComObject WScript.Shell).CreateShortcut('" + l.shortcut + "'); $s.TargetPath = '" + l.app + "'; $s.Save()"}, MayFail: true})
		case "linux":
			add(Step{Title: lang.T("install.step.appMenu"), Path: l.desktop, Content: []byte(desktopEntry(l.app)), Mode: 0o644})
			if icon := filepath.Join(o.From, "extrablocker.png"); exists(icon) {
				add(Step{Title: lang.T("install.step.appIcon"), Path: l.icon, Copy: icon, Mode: 0o644})
			}
		}
	}
	add(Step{Title: lang.T("install.step.serviceFolder"), Path: l.paths.Dir, Dir: true, Mode: 0o755})
	if o.GOOS == "windows" {
		// Language-independent SIDs: SYSTEM, Administrators, Users (read only).
		add(Step{Title: lang.T("install.step.serviceFolderAdmins"), Command: []string{"icacls.exe", l.paths.Dir,
			"/inheritance:r", "/grant:r", "*S-1-5-18:(OI)(CI)F", "*S-1-5-32-544:(OI)(CI)F", "*S-1-5-32-545:(OI)(CI)RX"}})
	}

	cfg := service.DefaultConfig()
	cfg.Engine = o.Engine
	// The network zones are this computer's own setting (printers and other names only
	// the local network knows), so an earlier config.json keeps them.
	if old, err := service.LoadConfig(stage(o.Root, l.paths.Config)); err == nil && len(old.Resolver.NetworkZones) > 0 {
		cfg.Resolver.NetworkZones = old.Resolver.NetworkZones
	}
	cfgJSON, _ := json.MarshalIndent(cfg, "", "  ")
	add(Step{Title: lang.T("install.step.config", "engine", o.Engine), Path: l.paths.Config, Content: append(cfgJSON, '\n'), Mode: 0o644})

	if !exists(stage(o.Root, l.paths.Policy)) {
		pol, from, notes, err := seedPolicy(o)
		if err != nil {
			return Plan{}, err
		}
		plan.Notes = append(plan.Notes, notes...)
		data, _ := json.MarshalIndent(pol, "", "  ")
		add(Step{Title: lang.T("install.step.policy", "from", from), Path: l.paths.Policy, Content: data, Mode: 0o644})
	} else {
		plan.Notes = append(plan.Notes, lang.T("install.note.keepPolicy", "path", l.paths.Policy))
	}

	switch o.GOOS {
	case "darwin":
		if o.Engine == "go" && exists(pythonController) {
			plan.Notes = append(plan.Notes, lang.T("install.note.python"))
			add(Step{Title: lang.T("install.step.stopPython"), Command: []string{pythonController, "stop"}, MayFail: true})
			for _, job := range pythonJobs {
				add(Step{Title: lang.T("install.step.disableJob", "job", job), Command: []string{"/bin/launchctl", "disable", "system/" + job}, MayFail: true})
			}
			add(Step{Title: lang.T("install.step.rememberPython"), Path: filepath.Join(l.paths.Dir, disabledMarker), Content: []byte("1\n"), Mode: 0o644})
		}
		add(Step{Title: lang.T("step.writeLaunchd"), Path: service.LaunchdPlist, Content: []byte(launchdPlist(l.daemon)), Mode: 0o644})
		add(Step{Title: lang.T("install.step.stopOld"), Command: []string{"/bin/launchctl", "bootout", "system/" + service.LaunchdLabel}, MayFail: true})
		add(Step{Title: lang.T("install.step.start"), Command: []string{"/bin/launchctl", "bootstrap", "system", service.LaunchdPlist}})
	case "linux":
		add(Step{Title: lang.T("step.writeUnit"), Path: "/etc/systemd/system/" + service.SystemdUnit, Content: []byte(systemdUnit(l.daemon)), Mode: 0o644})
		add(Step{Title: lang.T("install.step.reload"), Command: []string{"systemctl", "daemon-reload"}})
		add(Step{Title: lang.T("install.step.enable"), Command: []string{"systemctl", "enable", service.SystemdUnit}})
		add(Step{Title: lang.T("install.step.restart"), Command: []string{"systemctl", "restart", service.SystemdUnit}})
	case "windows":
		add(Step{Title: lang.T("install.step.stopOld"), Command: []string{"schtasks.exe", "/End", "/TN", service.WindowsTask}, MayFail: true})
		add(Step{Title: lang.T("install.step.task"), Command: []string{"schtasks.exe", "/Create",
			"/TN", service.WindowsTask, "/TR", `"` + l.daemon + `" run`, "/SC", "ONSTART", "/RU", "SYSTEM", "/RL", "HIGHEST", "/F"}})
		add(Step{Title: lang.T("install.step.start"), Command: []string{"schtasks.exe", "/Run", "/TN", service.WindowsTask}})
	}
	add(Step{Title: lang.T("install.step.wait"), Func: func() error { return waitForService(l.paths.Socket, 20*time.Second) },
		FuncNote: l.paths.Socket})
	if o.GOOS == "darwin" && !o.NoSanta {
		steps, notes := santaPlan(o)
		plan.Steps = append(plan.Steps, steps...)
		plan.Notes = append(plan.Notes, notes...)
	}
	if !o.NoBrowserPolicy {
		steps, _, notes := browserPolicy(o.GOOS, o.Root)
		plan.Steps = append(plan.Steps, steps...)
		plan.Notes = append(plan.Notes, notes...)
	}
	plan.Notes = append(plan.Notes,
		lang.T("install.note.recovery", "command", recoveryCommand(o.GOOS)),
		lang.T("install.note.health"))
	return plan, nil
}

func recoveryCommand(goos string) string {
	if goos == "windows" {
		return lang.T("install.asAdmin", "command", `"C:\Program Files\ExtraBlocker\extrablocker.exe" stop`)
	}
	return "sudo extrablocker stop"
}

// Uninstall makes the plan for taking ExtraBlocker off: DNS back first.
func Uninstall(o Options, recoverFn func() error) (Plan, error) {
	if o.GOOS == "" {
		o.GOOS = runtime.GOOS
	}
	l := layoutFor(o.GOOS)
	plan := Plan{OS: o.GOOS, Title: lang.T("install.uninstallTitle")}
	add := func(s Step) { plan.Steps = append(plan.Steps, s) }
	add(Step{Title: lang.T("install.step.recover"), Func: recoverFn, FuncNote: lang.T("install.note.same", "command", recoveryCommand(o.GOOS))})
	switch o.GOOS {
	case "darwin":
		add(Step{Title: lang.T("install.step.removeLaunchd"), Path: service.LaunchdPlist, Remove: true})
		if _, present := santa.Installed(o.Root); present {
			plan.Notes = append(plan.Notes, lang.T("install.note.santaStays"))
		}
		if exists(stage(o.Root, filepath.Join(l.paths.Dir, disabledMarker))) {
			for _, job := range pythonJobs {
				add(Step{Title: lang.T("install.step.enableJob", "job", job), Command: []string{"/bin/launchctl", "enable", "system/" + job}, MayFail: true})
			}
			plan.Notes = append(plan.Notes, lang.T("install.note.pythonBack"))
		}
	case "linux":
		add(Step{Title: lang.T("install.step.disable"), Command: []string{"systemctl", "disable", service.SystemdUnit}, MayFail: true})
		add(Step{Title: lang.T("install.step.removeUnit"), Path: "/etc/systemd/system/" + service.SystemdUnit, Remove: true})
		add(Step{Title: lang.T("install.step.reload"), Command: []string{"systemctl", "daemon-reload"}, MayFail: true})
	case "windows":
		add(Step{Title: lang.T("install.step.removeTask"), Command: []string{"schtasks.exe", "/Delete", "/TN", service.WindowsTask, "/F"}, MayFail: true})
	}
	_, undo, _ := browserPolicy(o.GOOS, o.Root)
	plan.Steps = append(plan.Steps, undo...)
	add(Step{Title: lang.T("install.step.removeService"), Path: l.daemon, Remove: true})
	if l.app != "" && exists(stage(o.Root, l.app)) {
		add(Step{Title: lang.T("install.step.removeApp"), Path: l.app, Remove: true})
	}
	for _, p := range []string{l.shortcut, l.desktop, l.icon} {
		if p != "" && exists(stage(o.Root, p)) {
			add(Step{Title: lang.T("step.remove", "name", filepath.Base(p)), Path: p, Remove: true})
		}
	}
	if o.Purge {
		add(Step{Title: lang.T("install.step.removePolicy"), Path: l.paths.Dir, Remove: true})
	} else {
		plan.Notes = append(plan.Notes, lang.T("install.note.policyKept", "folder", l.paths.Dir))
	}
	add(Step{Title: lang.T("install.step.removeCommand"), Path: l.cli, Remove: true})
	return plan, nil
}

// Text shows the plan, in the program's language.
func (p Plan) Text() string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s (%s)\n\n", p.Title, p.OS)
	l := lang.Labels("plan.remove", "plan.copy", "plan.to", "plan.folder", "plan.write", "plan.run")
	// "to" ends where "copy" ends, so that both paths start in the same column.
	to := strings.TrimRight(l[2], " ")
	to = strings.Repeat(" ", lang.Width(l[2])-lang.Width(to)) + to
	for i, s := range p.Steps {
		fmt.Fprintf(&b, "  %2d. %s\n", i+1, s.Title)
		switch {
		case s.Remove:
			fmt.Fprintf(&b, "      %s %s\n", l[0], s.Path)
		case s.Copy != "":
			fmt.Fprintf(&b, "      %s %s\n      %s %s\n", l[1], s.Copy, to, s.Path)
		case s.Dir:
			fmt.Fprintf(&b, "      %s %s\n", l[3], s.Path)
		case s.Path != "":
			fmt.Fprintf(&b, "      %s %s\n", l[4], s.Path)
		}
		if len(s.Command) > 0 {
			fmt.Fprintf(&b, "      %s %s\n", l[5], strings.Join(s.Command, " "))
		}
		if s.FuncNote != "" {
			fmt.Fprintf(&b, "      (%s)\n", s.FuncNote)
		}
	}
	if len(p.Notes) > 0 {
		b.WriteString("\n")
		for _, n := range p.Notes {
			fmt.Fprintf(&b, "  %s: %s\n", lang.T("plan.note"), n)
		}
	}
	return b.String()
}

// Run carries out the plan. With o.Root set, files go under it and commands and
// in-program work are only listed.
func Run(p Plan, o Options, out io.Writer) error {
	if o.Root == "" {
		if p.OS != runtime.GOOS {
			return errors.New(lang.T("plan.otherOS", "os", p.OS, "here", runtime.GOOS))
		}
		if !admin.Is() {
			return errors.New(lang.T("plan.needsAdmin"))
		}
	}
	for i, s := range p.Steps {
		fmt.Fprintf(out, "%2d/%d %s\n", i+1, len(p.Steps), s.Title)
		target := stage(o.Root, s.Path)
		var err error
		switch {
		case s.Path != "" && s.Remove:
			err = os.RemoveAll(target)
		case s.Path != "" && s.Dir:
			err = os.MkdirAll(target, s.Mode)
		case s.Path != "" && s.Copy != "":
			err = copyAny(s.Copy, target, s.Mode)
		case s.Path != "":
			err = writeAtomic(target, s.Content, s.Mode)
		}
		if err == nil && len(s.Command) > 0 {
			if o.Root != "" {
				fmt.Fprintf(out, "      (%s)\n", lang.T("install.run.notRun", "command", strings.Join(s.Command, " ")))
			} else if res, cerr := exec.Command(s.Command[0], s.Command[1:]...).CombinedOutput(); cerr != nil {
				if s.MayFail {
					fmt.Fprintf(out, "      (%s)\n", lang.T("install.run.mayFail", "reason", firstLine(string(res), cerr)))
				} else {
					err = fmt.Errorf("%v: %s", cerr, strings.TrimSpace(string(res)))
				}
			}
		}
		if err == nil && s.Func != nil {
			if o.Root != "" {
				fmt.Fprintf(out, "      (%s)\n", lang.T("install.run.skip"))
			} else if err = s.Func(); err != nil && s.MayFail {
				fmt.Fprintf(out, "      (%s)\n", lang.T("install.run.mayFail", "reason", err.Error()))
				err = nil
			}
		}
		if err != nil {
			return fmt.Errorf("%s: %w", lang.T("install.run.step", "n", i+1, "title", s.Title), err)
		}
	}
	return nil
}

func stage(root, path string) string {
	if root == "" || path == "" {
		return path
	}
	clean := strings.NewReplacer(":", "").Replace(path)
	return filepath.Join(root, filepath.FromSlash(strings.ReplaceAll(clean, `\`, "/")))
}

func exists(p string) bool {
	_, err := os.Stat(p)
	return err == nil
}

// rootOnly refuses a program folder the daily account could write to: launchd and
// systemd would run whatever it put there as root.
func rootOnly(root, dir string) error {
	if root != "" {
		return os.MkdirAll(stage(root, dir), 0o755)
	}
	info, err := os.Stat(dir)
	if errors.Is(err, os.ErrNotExist) {
		return os.MkdirAll(dir, 0o755)
	}
	if err != nil {
		return err
	}
	if !service.TrustedBy(0)(filepath.Join(dir, ".")) || info.Mode().Perm()&0o022 != 0 {
		return errors.New(lang.T("install.err.notRootOnly", "folder", dir))
	}
	return nil
}

func writeAtomic(path string, data []byte, mode fs.FileMode) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	if mode == 0 {
		mode = 0o644
	}
	tmp := fmt.Sprintf("%s.tmp-%d", path, os.Getpid())
	if err := os.WriteFile(tmp, data, mode); err != nil {
		return err
	}
	if err := os.Chmod(tmp, mode); err != nil {
		return err
	}
	return os.Rename(tmp, path)
}

// copyAny copies a file (atomically, so a running program can be replaced) or a folder.
func copyAny(from, to string, mode fs.FileMode) error {
	info, err := os.Stat(from)
	if err != nil {
		return err
	}
	if !info.IsDir() {
		data, err := os.ReadFile(from)
		if err != nil {
			return err
		}
		return writeAtomic(to, data, mode)
	}
	tmp := to + ".new"
	_ = os.RemoveAll(tmp)
	err = filepath.WalkDir(from, func(p string, d fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		rel, _ := filepath.Rel(from, p)
		dst := filepath.Join(tmp, rel)
		fi, err := d.Info()
		if err != nil {
			return err
		}
		switch {
		case d.IsDir():
			return os.MkdirAll(dst, 0o755)
		case fi.Mode()&fs.ModeSymlink != 0:
			link, err := os.Readlink(p)
			if err != nil {
				return err
			}
			return os.Symlink(link, dst)
		default:
			data, err := os.ReadFile(p)
			if err != nil {
				return err
			}
			return os.WriteFile(dst, data, fi.Mode().Perm())
		}
	})
	if err != nil {
		return err
	}
	_ = os.RemoveAll(to)
	return os.Rename(tmp, to)
}

// seedPolicy is the policy a new installation starts with. Taking over from the
// Python controller, that is its imported export plus the domains added by hand since
// (additions.json), so nothing that was blocked becomes open.
func seedPolicy(o Options) (core.Policy, string, []string, error) {
	src, additions := o.Seed, ""
	if src == "" && o.GOOS == "darwin" && exists(pythonSource) {
		src, additions = pythonSource, pythonAdditions
	}
	if src == "" {
		p := core.EnsureDNSList(core.Policy{Version: 1, Lists: []core.List{core.DefaultList("list-1")}})
		p.Normalize()
		return p, lang.T("install.from.default"), nil, nil
	}
	data, err := os.ReadFile(src)
	if err != nil {
		return core.Policy{}, "", nil, err
	}
	p, _, err := core.ImportColdTurkey(data)
	if err != nil {
		return core.Policy{}, "", nil, err
	}
	var notes []string
	if additions != "" {
		if raw, err := os.ReadFile(additions); err == nil {
			added, orphans, err := mergeAdditions(&p, raw)
			if err != nil {
				return core.Policy{}, "", nil, fmt.Errorf("%s: %w", additions, err)
			}
			if added > 0 {
				notes = append(notes, lang.T("install.note.additions", "n", added))
			}
			if len(orphans) > 0 {
				notes = append(notes, lang.T("install.note.orphans", "domains", strings.Join(orphans, ", ")))
			}
		}
	}
	p = core.EnsureDNSList(p)
	p.Normalize()
	return p, lang.T("install.from.file", "file", filepath.Base(src)), notes, nil
}

// mergeAdditions adds the controller's hand-added domains to their lists.
func mergeAdditions(p *core.Policy, raw []byte) (int, []string, error) {
	var file struct {
		Version   int `json:"version"`
		Additions []struct {
			Domain string `json:"domain"`
			Block  string `json:"block"`
		} `json:"additions"`
	}
	if err := json.Unmarshal(raw, &file); err != nil || file.Version != 1 {
		return 0, nil, errors.New(lang.T("install.err.format"))
	}
	added := 0
	var orphans []string
	for _, a := range file.Additions {
		rule, rerr := core.ParseUserInput(a.Domain)
		if rerr != nil || rule.Broad() {
			orphans = append(orphans, a.Domain)
			continue
		}
		var target *core.List
		for i := range p.Lists {
			if p.Lists[i].Name == a.Block {
				target = &p.Lists[i]
			}
		}
		if target == nil {
			orphans = append(orphans, a.Domain+" ("+a.Block+")")
			continue
		}
		dup := false
		for _, b := range target.Blocks {
			dup = dup || b == rule.Text
		}
		if !dup {
			target.Blocks = append(target.Blocks, rule.Text)
			added++
		}
	}
	return added, orphans, nil
}

func waitForService(socket string, limit time.Duration) error {
	end := time.Now().Add(limit)
	for time.Now().Before(end) {
		if c, err := net.DialTimeout("unix", socket, time.Second); err == nil {
			_ = c.SetDeadline(time.Now().Add(5 * time.Second))
			_, _ = c.Write([]byte(`{"op":"policy"}` + "\n"))
			buf := make([]byte, 64)
			n, _ := c.Read(buf)
			c.Close()
			if strings.Contains(string(buf[:n]), `"ok":true`) {
				return nil
			}
		}
		time.Sleep(300 * time.Millisecond)
	}
	return errors.New(lang.T("install.err.noAnswer", "log", logHint()))
}

func logHint() string {
	switch runtime.GOOS {
	case "darwin":
		return "/var/log/extrablockerd.log"
	case "linux":
		return "journalctl -u extrablocker"
	}
	return lang.T("install.eventViewer")
}

func firstLine(out string, err error) string {
	for _, l := range strings.Split(out, "\n") {
		if t := strings.TrimSpace(l); t != "" {
			return t
		}
	}
	return err.Error()
}

func launchdPlist(daemon string) string {
	return `<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0">
<dict>
	<key>Label</key><string>` + service.LaunchdLabel + `</string>
	<key>ProgramArguments</key>
	<array><string>` + daemon + `</string><string>run</string></array>
	<key>RunAtLoad</key><true/>
	<key>KeepAlive</key><true/>
	<key>ThrottleInterval</key><integer>10</integer>
	<key>ExitTimeOut</key><integer>30</integer>
	<key>StandardOutPath</key><string>/var/log/extrablockerd.log</string>
	<key>StandardErrorPath</key><string>/var/log/extrablockerd.log</string>
</dict>
</plist>
`
}

// browserPolicy turns the protection plan for the browsers into installation steps,
// and the steps that undo it. A file that is already there with other content is
// someone else's (a distribution's Firefox policy, for example): it is left alone and
// named in a note, and undoing only removes files that still hold ExtraBlocker's text.
func browserPolicy(goos, root string) (steps, undo []Step, notes []string) {
	plans, err := protect.Plans(goos, protect.DefaultOptions())
	if err != nil {
		return nil, nil, nil
	}
	for _, p := range plans {
		if p.Key != "browser" || !p.Ready {
			continue
		}
		for _, s := range p.Steps {
			if s.Path != "" {
				if data, err := os.ReadFile(stage(root, s.Path)); err == nil && string(data) != s.Content && !ownFolder(s.Path) {
					notes = append(notes, lang.T("install.note.foreign", "path", s.Path))
					continue
				}
				steps = append(steps, Step{Title: s.Title, Path: s.Path, Content: withBOM(s.Path, s.Content), Mode: s.Mode})
				if goos == "linux" {
					path, content := s.Path, s.Content
					undo = append(undo, Step{Title: lang.T("step.remove", "name", path), MayFail: true,
						Func: func() error { return removeIfOurs(path, content) }, FuncNote: lang.T("install.note.onlyOurs")})
				}
			}
			if len(s.Command) > 0 {
				if goos == "darwin" && s.Command[0] == "/usr/bin/open" {
					profile := s.Command[1]
					steps = append(steps, Step{Title: lang.T("install.step.openProfile"), MayFail: true,
						Func: func() error { return openForConsoleUser(profile) }, FuncNote: lang.T("install.note.asPerson")})
				} else {
					steps = append(steps, Step{Title: s.Title, Command: s.Command})
				}
			}
			if s.Manual != "" {
				notes = append(notes, s.Manual)
			}
		}
		if goos != "linux" {
			for _, s := range p.Undo {
				undo = append(undo, Step{Title: s.Title, Path: s.Path, Content: withBOM(s.Path, s.Content), Mode: s.Mode, Command: s.Command, MayFail: true})
			}
		}
	}
	return steps, undo, notes
}

// ownFolder says whether a path is in a folder of Extra Blocker's own (on a Mac and on
// Windows), where a file with other content is an earlier version of Extra Blocker's.
func ownFolder(path string) bool {
	return strings.HasPrefix(path, "/Library/Application Support/ExtraBlocker/") || strings.HasPrefix(path, `C:\ProgramData\ExtraBlocker\`)
}

// withBOM marks PowerShell scripts as UTF-8. Windows PowerShell 5 reads a script
// without the mark in the old code page, which garbles å, ä and ö.
func withBOM(path, content string) []byte {
	if strings.HasSuffix(strings.ToLower(path), ".ps1") && !strings.HasPrefix(content, "\ufeff") {
		return []byte("\ufeff" + content)
	}
	return []byte(content)
}

func removeIfOurs(path, content string) error {
	data, err := os.ReadFile(path)
	if err != nil || string(data) != content {
		return nil
	}
	return os.Remove(path)
}

// openForConsoleUser opens a file as the person at the screen, since the installer
// runs as root and macOS installs a profile only from that person's own session.
func openForConsoleUser(path string) error {
	uid := consoleUID()
	if uid <= 0 {
		return errors.New(lang.T("install.err.nobody", "path", path))
	}
	return exec.Command("/bin/launchctl", "asuser", fmt.Sprint(uid), "/usr/bin/open", path).Run()
}

// desktopEntry is the app's menu entry, its comment in every language.
func desktopEntry(app string) string {
	var comments strings.Builder
	for _, code := range lang.Languages[1:] {
		fmt.Fprintf(&comments, "Comment[%s]=%s\n", code, lang.In(code).T("install.desktopComment"))
	}
	return `[Desktop Entry]
Type=Application
Name=Extra Blocker
Comment=` + lang.In("en").T("install.desktopComment") + `
` + comments.String() + `Exec=` + app + `
Icon=extrablocker
Categories=Utility;Network;
Terminal=false
`
}

func systemdUnit(daemon string) string {
	return `[Unit]
Description=Extra Blocker (DNS blocking)
After=network.target
Before=nss-lookup.target
Wants=nss-lookup.target

[Service]
ExecStart=` + daemon + ` run
Restart=always
RestartSec=2
TimeoutStopSec=30

[Install]
WantedBy=multi-user.target
`
}

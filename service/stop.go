package service

import (
	"os"
	"strings"
	"time"

	"extrablocker/locale/lang"
	"extrablocker/sysdns"
)

// Service names on each system, shared with the installer.
const (
	LaunchdLabel = "se.extrablocker.appd"
	LaunchdPlist = "/Library/LaunchDaemons/se.extrablocker.appd.plist"
	SystemdUnit  = "extrablocker.service"
	WindowsTask  = "ExtraBlocker"
)

// santaApplied is where the service records its Santa rules. Tests point it elsewhere.
var santaApplied = func(goos string) string { return PathsFor(goos).Santa }

// Recover is `extrablocker stop`, the way back to a working computer:
//
//  1. Stop the service, so nothing points DNS here again. The Go service gives the
//     DNS back itself when it is stopped.
//  2. Give every network service its saved DNS back, and automatic DNS to any that
//     still points here without a record.
//  3. Stop the Python controller too, if it is installed (its own `extra-block stop`).
//  4. Empty the firewall anchor, if one was ever installed, and lift the Santa rules
//     the service applied (macOS).
//  5. Report what is broken, afterwards.
//
// It needs no network, no socket and no healthy installation. It lasts until the
// next restart, when the service starts again. The report is put in words only when
// it is read, so the language is looked up after the DNS is back.
func Recover(goos string, run sysdns.Runner, sw sysdns.Switcher) (*Report, error) {
	r := &Report{}
	note := r.say
	switch goos {
	case "darwin":
		if _, err := run.Run(30*time.Second, "/bin/launchctl", "bootout", "system/"+LaunchdLabel); err == nil {
			note("stop.service")
		}
	case "linux":
		if _, err := run.Run(30*time.Second, "systemctl", "stop", SystemdUnit); err == nil {
			note("stop.service")
		}
	case "windows":
		_, _ = run.Run(30*time.Second, "schtasks.exe", "/End", "/TN", WindowsTask)
		_, _ = run.Run(30*time.Second, "taskkill.exe", "/F", "/IM", "extrablockerd.exe")
	}

	report, err := sw.Restore(true)
	r.lines = append(r.lines, report.Text)
	if err != nil {
		r.lines = append(r.lines, func() string { return lang.T("stop.error", "error", err.Error()) })
	}

	switch goos {
	case "darwin":
		const controller = "/usr/local/bin/extra-block"
		if _, statErr := os.Stat(controller); statErr == nil {
			out, cerr := run.Run(90*time.Second, controller, "stop")
			if cerr != nil {
				note("stop.pythonFailed", "reason", firstLine(out, cerr))
			} else {
				note("stop.python", "output", firstLine(out, nil))
			}
		}
		const anchor = "se.extrablocker"
		if _, err := os.Stat("/etc/pf.anchors/" + anchor); err == nil {
			if _, ferr := run.Run(20*time.Second, "/sbin/pfctl", "-a", anchor, "-F", "all"); ferr == nil {
				note("stop.anchor", "anchor", anchor)
			} else {
				note("stop.anchorFailed", "anchor", anchor, "error", ferr.Error())
			}
		}
		// The apps the lists stopped may start again, like the sites. The service
		// puts the rules back when it starts.
		if key, args := liftSanta(santaApplied(goos), run); key != "" {
			note(key, args...)
		}
	case "linux":
		if _, ferr := run.Run(10*time.Second, "nft", "delete", "table", "inet", "extrablocker"); ferr == nil {
			note("stop.table")
		}
	case "windows":
		if _, ferr := run.Run(30*time.Second, "powershell.exe", "-NoProfile", "-Command",
			"Remove-NetFirewallRule -Group 'ExtraBlocker' -ErrorAction SilentlyContinue"); ferr == nil {
			note("stop.rules")
		}
	}
	sw.FlushCaches()

	// Damage report, after DNS is back.
	var missing []string
	switch goos {
	case "darwin":
		for _, p := range []string{LaunchdPlist, "/usr/local/bin/extrablockerd"} {
			if _, statErr := os.Stat(p); statErr != nil {
				missing = append(missing, p)
			}
		}
	case "linux":
		for _, p := range []string{"/etc/systemd/system/" + SystemdUnit, "/usr/local/bin/extrablockerd"} {
			if _, statErr := os.Stat(p); statErr != nil {
				missing = append(missing, p)
			}
		}
	}
	if len(missing) > 0 {
		note("stop.broken", "paths", strings.Join(missing, ", "))
		note("stop.reinstall")
	} else {
		note("stop.restart")
	}
	return r, err
}

// Report is what Recover did, put in words when it is read.
type Report struct{ lines []func() string }

func (r *Report) say(key string, args ...any) {
	r.lines = append(r.lines, func() string { return lang.T(key, args...) })
}

// Text is the report in the program's language (lang.Use), a line for each thing done.
func (r *Report) Text() string {
	var b strings.Builder
	for _, line := range r.lines {
		if s := strings.TrimRight(line(), "\n"); s != "" {
			b.WriteString(s + "\n")
		}
	}
	return b.String()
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

package main

import (
	"os/exec"
	"runtime"
	"sync"
	"time"

	"extrablocker/santa"
)

// santaWatch asks Santa whether it runs at most every 30 seconds, in the background,
// so a Santa that does not answer can never hold the window up.
type santaWatch struct {
	mu    sync.Mutex
	info  santa.Info
	at    time.Time
	busy  bool
	macOS string
	once  sync.Once
}

func (w *santaWatch) get() santa.Info {
	w.once.Do(func() { w.macOS = santa.MacOSVersion() })
	w.mu.Lock()
	defer w.mu.Unlock()
	if !w.busy && time.Since(w.at) > 30*time.Second {
		w.busy = true
		go func() {
			info := santa.Status(santa.Exec)
			w.mu.Lock()
			w.info, w.at, w.busy = info, time.Now(), false
			w.mu.Unlock()
		}()
	}
	return w.info
}

// note is the apps note for this computer (see appsNote).
func (w *santaWatch) note() (string, bool) {
	if runtime.GOOS != "darwin" {
		return appsNote(runtime.GOOS, santa.Info{}, "")
	}
	info := w.get() // reads the macOS version first
	return appsNote(runtime.GOOS, info, w.macOS)
}

// appsNote says why apps in a list are not stopped here, if they are not, and
// whether Santa waits for approval in System Settings.
func appsNote(goos string, info santa.Info, macOS string) (note string, waiting bool) {
	if goos != "darwin" {
		return T("santa.macOnly"), false
	}
	// Without Santa the service still closes the apps once a minute, but nothing
	// stops them from being started again in between.
	switch info.State {
	case santa.Missing:
		rel := santa.Pinned()
		if macOS != "" && santa.CompareVersions(macOS, rel.MacOS) < 0 {
			return T("santa.tooOld", "version", rel.MacOS), false
		}
		return T("santa.missing"), false
	case santa.Inactive:
		return T("santa.waiting"), true
	}
	return "", false
}

// OpenSantaSettings opens Privacy & Security, where Santa is allowed (macOS 14) and
// Full Disk Access is.
func (a *App) OpenSantaSettings() Result {
	if runtime.GOOS != "darwin" {
		return Result{Message: T("msg.macOnly")}
	}
	if err := exec.Command("/usr/bin/open", "x-apple.systempreferences:com.apple.preference.security").Start(); err != nil {
		return Result{Message: err.Error()}
	}
	return Result{OK: true}
}

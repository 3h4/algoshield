package install

import (
	"fmt"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"

	"extrablocker/locale/lang"
	"extrablocker/santa"
)

// The note "santa.approval" is what the person has to do once after Santa is
// installed. macOS asks for both and no installer can do it for them without device
// management.

// santaPlan installs the Santa package next to the programs (the folder from build.sh)
// when this Mac has no Santa or an older one. Never over a newer or unreadable Santa,
// never on a macOS that Santa does not run on, and only a package that matches the
// pinned release and North Pole Security's signature. A failure leaves the rest of
// the installation alone: Santa is only for the apps.
//
// The Mac package does not come here (its postinstall passes --no-santa): it carries
// Santa as a choice of its own, since one installer must not start another.
func santaPlan(o Options) (steps []Step, notes []string) {
	rel := santa.Pinned()
	pkg := filepath.Join(o.From, rel.File)
	version, present := santa.Installed(o.Root)
	switch {
	case present && version == "":
		return nil, []string{lang.T("santa.unreadable")}
	case present && santa.CompareVersions(version, rel.Version) >= 0:
		return nil, []string{lang.T("santa.present", "version", version)}
	case !exists(pkg) && !present:
		return nil, []string{lang.T("santa.notHere")}
	case !exists(pkg):
		return nil, nil
	}
	mac := o.MacOS
	if mac == "" && o.GOOS == runtime.GOOS {
		mac = santa.MacOSVersion()
	}
	if mac != "" && santa.CompareVersions(mac, rel.MacOS) < 0 {
		return nil, []string{lang.T("santa.macosTooOld", "version", rel.Version, "macos", rel.MacOS)}
	}
	title := lang.T("santa.install", "version", rel.Version)
	if present {
		title = lang.T("santa.update", "old", version, "version", rel.Version)
	}
	steps = append(steps, Step{Title: title, MayFail: true,
		FuncNote: lang.T("santa.installNote", "command", "installer -pkg "+pkg+" -target /"),
		Func: func() error {
			if err := santa.Verify(pkg, rel); err != nil {
				return err
			}
			out, err := exec.Command("/usr/sbin/installer", "-pkg", pkg, "-target", "/").CombinedOutput()
			if err != nil {
				return fmt.Errorf("installer: %s", lastLine(string(out), err))
			}
			return nil
		}})
	return steps, []string{lang.T("santa.approval")}
}

func lastLine(out string, err error) string {
	lines := strings.Split(strings.TrimSpace(out), "\n")
	if l := strings.TrimSpace(lines[len(lines)-1]); l != "" {
		return l
	}
	if err != nil {
		return err.Error()
	}
	return ""
}

package service

import (
	"encoding/json"
	"log"
	"os"
	"sort"
	"strings"
	"time"

	"extrablocker/core"
	"extrablocker/santa"
	"extrablocker/sysdns"
)

// santaRun runs santactl. Tests stand in for it.
var santaRun santa.Runner = santa.Exec

// SantaRules are the Santa rules the active lists want at a minute of the week, as
// "<kind> <identifier>". Path and unsigned apps cannot be Santa rules and are left
// out, never approximated. So are the apps needed to get the computer back.
func SantaRules(pol core.Policy, minute int) map[string]bool {
	desired := map[string]bool{}
	for _, l := range pol.Lists {
		if !core.IsActive(l, minute) {
			continue
		}
		for _, a := range l.Apps {
			if a.Protected() {
				continue
			}
			switch a.Kind {
			case core.KindSigningID:
				desired["signingid "+a.TeamID+":"+a.BundleID] = true
			case core.KindTeamID:
				desired["teamid "+a.TeamID] = true
			case core.KindPlatform:
				desired["signingid platform:"+a.BundleID] = true
			}
		}
	}
	return desired
}

// SyncSanta makes Santa's block rules match the apps of the lists that are active
// now (macOS). It waits while Santa is missing or not approved yet, and tries again
// the next minute.
func SyncSanta(p Paths, pol core.Policy) {
	if _, err := santa.Stat(santa.Ctl); err != nil {
		// No Santa, no rules. Forget what was applied, so that a Santa installed
		// later gets every rule.
		_ = os.Remove(p.Santa)
		return
	}
	desired := SantaRules(core.WithoutPaused(pol, time.Now()), core.MinuteOfWeek(time.Now()))
	applied := readApplied(p.Santa)
	if sameRules(desired, applied) {
		return
	}
	if santa.Status(santaRun).State != santa.Running {
		return
	}
	for _, rule := range sortedRules(desired) {
		if applied[rule] {
			continue
		}
		kind, id, _ := strings.Cut(rule, " ")
		if out, err := santaRun(20*time.Second, santa.Ctl, "rule", "--block", "--"+kind, "--identifier", id); err == nil {
			applied[rule] = true
		} else {
			log.Printf("santa block %s failed: %s", rule, firstLine(out, err))
		}
	}
	for _, rule := range sortedRules(applied) {
		if desired[rule] {
			continue
		}
		kind, id, _ := strings.Cut(rule, " ")
		if out, err := santaRun(20*time.Second, santa.Ctl, "rule", "--remove", "--"+kind, "--identifier", id); err == nil {
			delete(applied, rule)
		} else {
			log.Printf("santa remove %s failed: %s", rule, firstLine(out, err))
		}
	}
	writeApplied(p.Santa, applied)
}

// liftSanta removes every Santa rule ExtraBlocker has applied, for `stop` and
// uninstalling. It stops at the first failure, so a Santa that does not answer
// cannot hold the recovery up for long. It says what it did as a text's key and its
// values, an empty key when there was nothing to do.
func liftSanta(path string, run sysdns.Runner) (string, []any) {
	applied := readApplied(path)
	if len(applied) == 0 {
		return "", nil
	}
	if _, err := santa.Stat(santa.Ctl); err != nil {
		_ = os.Remove(path)
		return "", nil
	}
	total := len(applied)
	for _, rule := range sortedRules(applied) {
		kind, id, _ := strings.Cut(rule, " ")
		if out, err := run.Run(10*time.Second, santa.Ctl, "rule", "--remove", "--"+kind, "--identifier", id); err != nil {
			writeApplied(path, applied)
			return "stop.santaLeft", []any{"left", len(applied), "total", total, "reason", firstLine(out, err)}
		}
		delete(applied, rule)
	}
	writeApplied(path, applied)
	return "stop.santa", []any{"n", total}
}

func readApplied(path string) map[string]bool {
	applied := map[string]bool{}
	if data, err := os.ReadFile(path); err == nil {
		var list []string
		_ = json.Unmarshal(data, &list)
		for _, r := range list {
			applied[r] = true
		}
	}
	return applied
}

func writeApplied(path string, applied map[string]bool) {
	list := sortedRules(applied)
	if list == nil {
		list = []string{}
	}
	data, _ := json.Marshal(list)
	_ = writeFile(path, data)
}

func sortedRules(m map[string]bool) []string {
	var list []string
	for r := range m {
		list = append(list, r)
	}
	sort.Strings(list)
	return list
}

func sameRules(a, b map[string]bool) bool {
	if len(a) != len(b) {
		return false
	}
	for r := range a {
		if !b[r] {
			return false
		}
	}
	return true
}

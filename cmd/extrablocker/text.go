package main

// The command's languages. Every text a person reads is in lang/<code>.json, one file
// per language, and falls back to English key by key. Texts the app also shows (days,
// rule errors, why a site is blocked, the padlock's reasons, DNS protection) and the
// texts of the installer, the protection plans, the recovery report and the text
// file are the shared ones in locale/lang. The command follows the computer's
// language, --lang or EXTRABLOCKER_LANG choose another.
//
// Times are written with 24 hours and English day names, as the text file has them.

import (
	"embed"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"unicode"

	"extrablocker/core"
	"extrablocker/locale"
	"extrablocker/store"
)

//go:embed lang/*.json
var langFiles embed.FS

var tx *locale.Texts

// setLanguage chooses the language for a tag such as sv, en-GB or the computer's, for
// the command's own texts and for what the packages it uses print.
func setLanguage(tag string) {
	code, _ := locale.Match(tag)
	tx = locale.Load(code, func(c string) ([]byte, error) { return langFiles.ReadFile("lang/" + c + ".json") })
	locale.Use(tx)
}

// texts are the texts of the language in use, the computer's unless chosen.
func texts() *locale.Texts {
	if tx == nil {
		setLanguage(locale.System())
	}
	return tx
}

// T is the text for key in the language in use, with {name} filled in from pairs.
func T(key string, args ...any) string { return texts().T(key, args...) }

// join writes a, b and c in the language.
func join(items []string) string { return texts().Join(items) }

// listName is a list's name, the DNS services list's in the language.
func listName(name string) string { return texts().ListName(name) }

// lang is the code of the language in use.
func lang() string { return texts().Code }

// Times and days

func clock(m int) string {
	if m >= 1440 {
		return "24:00"
	}
	return fmt.Sprintf("%02d:%02d", m/60, m%60)
}

func dayName(d int) string { return T("day." + strconv.Itoa(d)) }

func timeLabel(m int) string { return dayName(m/1440) + " " + clock(m%1440) }

// when is a moment in the coming week from now: a time today, otherwise with its day.
func when(target, from int) string {
	if target/1440 == from/1440 {
		return T("cli.when.today", "time", clock(target%1440))
	}
	return T("cli.when.day", "day", dayName(target/1440), "time", clock(target%1440))
}

func statusLine(l core.List, m int) string {
	active := core.IsActive(l, m)
	step, ok := core.MinutesUntilChange(l, m)
	if !ok {
		if active {
			return T("status.always")
		}
		return T("status.never")
	}
	at := (m + step) % core.WeekMinutes
	if active {
		return T("status.blockingUntil", "when", when(at, m))
	}
	return T("status.openUntil", "when", when(at, m))
}

// days writes a set of days: every day, weekdays, weekends, or the days with runs of
// three or more as a range, Monday first.
func days(list []int) string {
	set := map[int]bool{}
	for _, d := range list {
		set[d] = true
	}
	switch {
	case len(set) == 7:
		return T("sched.everyDay")
	case len(set) == 5 && set[1] && set[2] && set[3] && set[4] && set[5]:
		return T("sched.weekdays")
	case len(set) == 2 && set[0] && set[6]:
		return T("sched.weekends")
	}
	var parts []string
	var run []int
	flush := func() {
		if len(run) >= 3 {
			parts = append(parts, T("sched.dayRange", "from", dayName(run[0]), "to", dayName(run[len(run)-1])))
		} else {
			for _, d := range run {
				parts = append(parts, dayName(d))
			}
		}
		run = nil
	}
	for _, d := range core.WeekOrder {
		if set[d] {
			run = append(run, d)
		} else {
			flush()
		}
	}
	flush()
	return strings.Join(parts, T("join.sep"))
}

// describe is one time in a schedule in words.
func describe(p core.Period) string {
	if p.Start == 0 && p.End == 1440 {
		return T("sched.allDay", "days", days(p.Days))
	}
	if p.Overnight() {
		return T("sched.periodNext", "days", days(p.Days), "from", clock(p.Start), "to", clock(p.End))
	}
	return T("sched.period", "days", days(p.Days), "from", clock(p.Start), "to", clock(p.End))
}

// periodLine is a time the way it is typed and the text file has it, with English day
// names in every language. Swedish ones are read too.
func periodLine(p core.Period) string { return core.PeriodText(p) }

// Lists, rules and decisions

// lockedError is a change refused by the padlock, its reasons in the language.
type lockedError struct{ reasons []string }

func (e *lockedError) Error() string { return strings.Join(e.reasons, ". ") }

// save commits a change and says a refusal by the padlock in the language.
func save(s store.Store, old, next core.Policy) (core.Policy, error) {
	saved, err := store.Commit(s, old, next)
	var locked *store.LockedError
	if errors.As(err, &locked) {
		var reasons []string
		for _, r := range core.UnlockReasons(old, next) {
			reasons = append(reasons, texts().Reason(r))
		}
		if len(reasons) == 0 {
			reasons = locked.Reasons
		}
		return saved, &lockedError{reasons: reasons}
	}
	return saved, err
}

// Width on screen

// width is how many columns s takes in a terminal: wide East Asian characters take
// two, combining marks none.
func width(s string) int {
	w := 0
	for _, r := range s {
		switch {
		case unicode.In(r, unicode.Mn, unicode.Me, unicode.Cf):
		case wide(r):
			w += 2
		default:
			w++
		}
	}
	return w
}

func wide(r rune) bool {
	return r >= 0x1100 && r <= 0x115F || r >= 0x2E80 && r <= 0xA4CF || r >= 0xAC00 && r <= 0xD7A3 ||
		r >= 0xF900 && r <= 0xFAFF || r >= 0xFE30 && r <= 0xFE4F || r >= 0xFF00 && r <= 0xFF60 ||
		r >= 0xFFE0 && r <= 0xFFE6 || r >= 0x20000 && r <= 0x3FFFD
}

// pad fills s with spaces to n columns.
func pad(s string, n int) string { return s + strings.Repeat(" ", max(0, n-width(s))) }

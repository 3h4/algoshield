package main

// State is what every page starts from: the status of the service or practice mode,
// the padlock, the lists in short and the DNS protection.

import (
	"runtime"
	"time"

	"extrablocker/core"
	"extrablocker/protect"
)

type State struct {
	NeedsSetup    bool
	Mode          string
	Where         string
	Protecting    bool
	Detail        string
	Engine        string
	Queries       uint64
	Blocked       uint64
	Problems      []string
	AppsNote      string // why app blocking is not working here, if it is not
	SantaWaiting  bool   // Santa is installed but waits for approval in System Settings
	Unlocked      bool
	DevAdmin      bool // the app asks for an administrator itself and accepts any answer
	UnlockMinutes int
	Time          string
	Sim           string // the simulated time's ID, see simulate.go
	SimLabel      string
	SimMinute     int // the minute of the week the app shows, simulated or now
	Sims          []SimOption
	Lists         []ListSummary
	DNS           *ListSummary
	Checks        []protect.Check
	ProfilesPlace string // where System Settings keeps profiles, for the browser profile guide
}

type ListSummary struct {
	ID, Name, Color, Status, Purpose string
	Active, Paused                   bool
	Blocks, Exceptions, Apps         int
}

func (a *App) State() State {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.st == nil {
		a.st = openStore() // the service may have been installed since the app started
	}
	s := State{Sim: a.sim}
	s.Sims = a.simOptions()
	for _, x := range s.Sims {
		if x.ID == a.sim {
			s.SimLabel = x.Label
		}
	}
	p, err := a.load()
	if err != nil {
		s.NeedsSetup = true
		return s
	}
	st := a.st.Status()
	s.Mode, s.Where, s.Protecting, s.Detail = st.Mode, a.st.Where(), st.Protecting, lang().texts.StatusDetail(st)
	s.Engine, s.Queries, s.Blocked, s.Problems = st.Engine, st.Queries, st.Blocked, st.Problems
	s.DevAdmin = a.devAdmin()
	if st.Code == "no-answer" {
		s.Problems = []string{T("detail.no-answer")}
	}
	if ok, until := a.st.Unlocked(); ok {
		s.Unlocked = true
		if !until.IsZero() {
			s.UnlockMinutes = int(time.Until(until).Minutes()) + 1
		}
	}
	// A simulated time is for working on schedules, which needs the padlock. When it
	// locks again the app shows the real time.
	if !s.Unlocked {
		a.sim = "now"
		s.Sim, s.SimLabel = "now", T("sim.now")
	}
	m := a.minute()
	s.SimMinute = m
	s.Time = DayAndClock(m)
	for _, l := range p.Lists {
		sum := listSummary(l, m)
		if l.Purpose == core.DNSPurpose {
			s.DNS = &sum
		} else {
			s.Lists = append(s.Lists, sum)
		}
	}
	s.Checks = lang().texts.Checks()
	if runtime.GOOS == "darwin" {
		s.ProfilesPlace = profilesPlace()
	}
	s.AppsNote, s.SantaWaiting = a.santa.note()
	return s
}

func listSummary(l core.List, m int) ListSummary {
	return listSummaryAt(l, m, time.Now())
}

func listSummaryAt(l core.List, m int, now time.Time) ListSummary {
	s := ListSummary{ID: l.ID, Name: listName(l), Color: l.Color, Status: statusLine(l, m), Purpose: l.Purpose,
		Active: core.IsActive(l, m), Blocks: len(l.Blocks), Exceptions: len(l.Exceptions), Apps: len(l.Apps)}
	// A pause goes by the real clock, also while a time is simulated.
	if l.Paused(now) {
		s.Paused, s.Active = true, false
		s.Status = T("status.pausedUntil", "when", pauseEnd(time.Unix(l.PausedUntil, 0), now))
		if l.PausedUntil == core.PausedForever {
			s.Status = T("status.off")
		}
	}
	return s
}

// pauseEnd is when a pause ends: "06:00" today, otherwise with the day.
func pauseEnd(until, now time.Time) string {
	m := until.Hour()*60 + until.Minute()
	if until.YearDay() == now.YearDay() && until.Year() == now.Year() {
		return T("time.at", "time", Clock(m))
	}
	return DayAndClock(int(until.Weekday())*1440 + m)
}

// statusLine says whether a list blocks at minute m of the week, and until when.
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
	when := T("time.at", "time", Clock(at%1440))
	if at/1440 != m/1440 {
		when = DayAndClock(at)
	}
	if active {
		return T("status.blockingUntil", "when", when)
	}
	return T("status.openUntil", "when", when)
}

// listName is a list's name. The DNS services list has its name in every language,
// as long as nobody has renamed it.
func listName(l core.List) string {
	if l.Purpose == core.DNSPurpose {
		return lang().texts.ListName(l.Name)
	}
	return l.Name
}

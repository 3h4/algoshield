package main

// One list in full, for its pages, and creating, renaming, recolouring, pausing and
// deleting lists.

import (
	"errors"
	"strings"
	"time"

	"extrablocker/core"
)

type ListDetail struct {
	ListSummary
	BlockRules     []Rule
	ExceptionRules []Rule
	AppItems       []AppItem
	Schedule       []PeriodDTO
	ScheduleText   []string
	ColdTurkeyOnly []string
}

func (a *App) List(id string) ListDetail {
	p, err := a.load()
	if err != nil {
		return ListDetail{}
	}
	l := p.Find(id)
	if l == nil {
		return ListDetail{}
	}
	m := a.NowMinute()
	d := ListDetail{ListSummary: listSummary(*l, m), ColdTurkeyOnly: l.ColdTurkeyOnly, ScheduleText: []string{}}
	d.BlockRules, d.ExceptionRules = ruleItems(l.Blocks), ruleItems(l.Exceptions)
	d.AppItems = []AppItem{}
	for _, ap := range l.Apps {
		d.AppItems = append(d.AppItems, appItem(ap))
	}
	d.Schedule = []PeriodDTO{}
	for _, s := range l.Schedule {
		d.Schedule = append(d.Schedule, periodDTO(s))
		d.ScheduleText = append(d.ScheduleText, describePeriod(s))
	}
	return d
}

func (a *App) NewList(name, color string) Result {
	name = strings.TrimSpace(name)
	if name == "" {
		return Result{Message: T("msg.writeName")}
	}
	return a.commit(func(p *core.Policy) error {
		l := core.NewList(p.NewListID(), name, color)
		p.Lists = append(p.Lists, l)
		return nil
	}, T("msg.listCreated", "name", name))
}

func (a *App) RenameList(id, name string) Result {
	name = strings.TrimSpace(name)
	if name == "" {
		return Result{Message: T("msg.writeName")}
	}
	return a.changeList(id, func(l *core.List) error {
		l.Name = name
		return nil
	}, T("msg.listRenamed", "name", name))
}

func (a *App) RecolorList(id, color string) Result {
	return a.changeList(id, func(l *core.List) error {
		l.Color = color
		return nil
	}, T("msg.colorChanged"))
}

func (a *App) DeleteList(id string) Result {
	return a.commit(func(p *core.Policy) error {
		kept := p.Lists[:0]
		for _, l := range p.Lists {
			if l.ID != id {
				kept = append(kept, l)
			}
		}
		p.Lists = kept
		return nil
	}, T("msg.listDeleted"))
}

// PauseList pauses a list for an hour ("timme"), until the next 06:00 ("morgon") or
// until someone turns it on ("av"). Pausing needs the padlock like everything that
// blocks less. The DNS services list cannot be paused.
func (a *App) PauseList(id, how string) Result {
	now := time.Now()
	until := now.Add(time.Hour)
	if how == "morgon" {
		until = time.Date(now.Year(), now.Month(), now.Day(), 6, 0, 0, 0, now.Location())
		if !until.After(now) {
			until = until.AddDate(0, 0, 1)
		}
	}
	stamp, ok := until.Unix(), T("msg.pausedUntil", "when", pauseEnd(until, now))
	if how == "av" {
		stamp, ok = core.PausedForever, T("msg.listOff")
	}
	return a.changeList(id, func(l *core.List) error {
		if l.Purpose == core.DNSPurpose {
			return errors.New(T("msg.dnsNoPause"))
		}
		l.PausedUntil = stamp
		return nil
	}, ok)
}

// ResumeList ends a pause at once. It blocks more, so it never needs the padlock.
func (a *App) ResumeList(id string) Result {
	return a.changeList(id, func(l *core.List) error { l.PausedUntil = 0; return nil }, T("msg.listOn"))
}

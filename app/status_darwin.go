package main

/*
#include <stdlib.h>
void installShield(void);
void showShieldMenu(const char *json);
*/
import "C"

import (
	"context"
	"encoding/json"
	"sync"
	"time"
	"unsafe"

	"extrablocker/core"
	wruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

// There is one status item for the lifetime of the desktop process.
var shield struct {
	once sync.Once
	app  *App
	ctx  context.Context
}

func (a *App) installStatusMenu(ctx context.Context) {
	shield.once.Do(func() {
		shield.app, shield.ctx = a, ctx
		C.installShield()
	})
}

type shieldList struct{ ID, Name, Color, Status string }
type shieldMenu struct {
	Open, List, New, Active, Inactive, Add, About, Quit, Mode, Empty string
	On, Off                                                          []shieldList
	Ready                                                            bool
}

// Always use the wall clock, even when the schedule editor simulates another time.
func makeShieldMenu(p core.Policy, now time.Time, ready bool) shieldMenu {
	m := shieldMenu{Open: T("tray.open"), List: T("tray.list"),
		New: T("list.new"), Active: T("tray.active"), Inactive: T("tray.inactive"), Add: T("tray.add"),
		About: T("tray.about"), Quit: T("tray.quit"), Mode: T("card.dev"),
		On: []shieldList{}, Off: []shieldList{}, Empty: T("tray.empty"), Ready: ready}
	if !ready {
		m.Empty = T("msg.noPolicy")
		return m
	}
	minute := core.MinuteOfWeek(now)
	for _, l := range p.Lists {
		if l.Purpose == core.DNSPurpose {
			continue
		}
		summary := listSummaryAt(l, minute, now)
		item := shieldList{l.ID, l.Name, l.Color, summary.Status}
		if summary.Active {
			m.On = append(m.On, item)
		} else {
			m.Off = append(m.Off, item)
		}
	}
	return m
}

//export requestShieldMenu
func requestShieldMenu() {
	// Reading a development service must never block AppKit's main thread.
	go func() {
		a := shield.app
		a.mu.Lock()
		if a.st == nil {
			a.st = openStore()
		}
		p, err := a.load()
		a.mu.Unlock()
		data, _ := json.Marshal(makeShieldMenu(p, time.Now(), err == nil))
		c := C.CString(string(data))
		defer C.free(unsafe.Pointer(c))
		C.showShieldMenu(c)
	}()
}

//export shieldAction
func shieldAction(action, id *C.char) {
	kind, key := C.GoString(action), C.GoString(id)
	go func() {
		ctx := shield.ctx
		showDesktop(ctx)
		if kind != "open" {
			wruntime.EventsEmit(ctx, "shield", kind, key)
		}
	}()
}

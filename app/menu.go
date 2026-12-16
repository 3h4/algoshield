package main

// The window's menu: the app menu on macOS, Edit (without it copy and paste do not
// work in text fields on macOS) and View with the two layouts and the appearance.
// View's texts follow the language the interface chooses (SetLanguage). The app menu
// and Edit are Wails' own and stay in English, and the About box keeps the computer's
// language, since Wails writes it once when the window opens.

import (
	"context"
	"runtime"
	"sync"

	"github.com/wailsapp/wails/v2/pkg/menu"
	"github.com/wailsapp/wails/v2/pkg/menu/keys"
	wruntime "github.com/wailsapp/wails/v2/pkg/runtime"
)

type windowMenu struct {
	mu     sync.Mutex
	texts  map[*menu.MenuItem]string // the items with a text of ours, by its key
	themes map[string]*menu.MenuItem // the appearances, by name, see theme.go
}

// newMenu builds the menu in the language in use.
func (a *App) newMenu() *menu.Menu {
	a.menu.mu.Lock()
	defer a.menu.mu.Unlock()
	a.menu.texts = map[*menu.MenuItem]string{}
	root := menu.NewMenu()
	if runtime.GOOS == "darwin" {
		root.Append(menu.AppMenu())
	}
	root.Append(menu.EditMenu())
	view := menu.NewMenu()
	root.Append(a.menu.label(menu.SubMenu(T("menu.view"), view), "menu.view"))
	if developmentMenu() {
		open := view.AddText(T("tray.open"), keys.CmdOrCtrl("o"), func(_ *menu.CallbackData) { showDesktop(a.ctx) })
		a.menu.label(open, "tray.open")
		view.AddSeparator()
	}
	layout := func(name string) menu.Callback {
		return func(_ *menu.CallbackData) { wruntime.EventsEmit(a.ctx, "layout", name) }
	}
	a.menu.label(view.AddText(T("menu.lists"), keys.CmdOrCtrl("1"), layout("lists")), "menu.lists")
	a.menu.label(view.AddText(T("menu.pages"), keys.CmdOrCtrl("2"), layout("pages")), "menu.pages")
	view.AddSeparator()
	a.addThemeMenu(view)
	return root
}

// label keeps the key of an item's text, so the item can follow the language.
func (m *windowMenu) label(item *menu.MenuItem, key string) *menu.MenuItem {
	m.texts[item] = key
	return item
}

// relabelMenu writes the menu's own texts in the language in use, and has the window
// show them. The preview in a browser has no menu.
func (a *App) relabelMenu() {
	a.menu.mu.Lock()
	defer a.menu.mu.Unlock()
	for item, key := range a.menu.texts {
		item.Label = T(key)
	}
	if a.ctx != nil && len(a.menu.texts) > 0 {
		wruntime.MenuUpdateApplicationMenu(a.ctx)
	}
}

func showDesktop(ctx context.Context) {
	wruntime.Show(ctx)
	wruntime.WindowUnminimise(ctx)
	wruntime.WindowShow(ctx)
}

package main

import (
	"path/filepath"
	"strings"
	"testing"

	"extrablocker/core"
	"extrablocker/santa"
	"extrablocker/store"
)

func TestAppsNoteFollowsSanta(t *testing.T) {
	cases := []struct {
		goos    string
		info    santa.Info
		macOS   string
		want    string // a phrase the note must have, "" for no note
		waiting bool
	}{
		{"darwin", santa.Info{State: santa.Running, Mode: "Monitor"}, "14.6", "", false},
		{"darwin", santa.Info{}, "14.6", "", false}, // not asked yet
		{"darwin", santa.Info{State: santa.Inactive}, "14.6", "väntar på ditt godkännande", true},
		{"darwin", santa.Info{State: santa.Missing}, "14.6", "följer med installationspaketet", false},
		{"darwin", santa.Info{State: santa.Missing}, "13.6", "kräver macOS " + santa.Pinned().MacOS, false},
		{"linux", santa.Info{}, "", "bara på Mac", false},
		{"windows", santa.Info{}, "", "bara på Mac", false},
	}
	for _, c := range cases {
		note, waiting := appsNote(c.goos, c.info, c.macOS)
		if c.want == "" && note != "" || c.want != "" && !strings.Contains(note, c.want) || waiting != c.waiting {
			t.Errorf("%s %+v %s: %q %v", c.goos, c.info, c.macOS, note, waiting)
		}
		// No semicolons or dashes in what the app says.
		if strings.ContainsAny(note, ";–—") || strings.Contains(note, " - ") {
			t.Errorf("punctuation in %q", note)
		}
	}
}

func TestAppsNeededToRecoverCannotBeAdded(t *testing.T) {
	f := &store.File{Path: filepath.Join(t.TempDir(), "policy.json")}
	p := core.EnsureDNSList(core.Policy{Version: 1, Lists: []core.List{core.NewList("list-1", "Kväll", "#000000")}})
	if err := f.Save(p); err != nil {
		t.Fatal(err)
	}
	a := &App{st: f, sim: "now"}
	for _, c := range []Candidate{
		{Name: "Terminal", Kind: "platform", BundleID: "com.apple.Terminal"},
		{Name: "Systeminställningar", Kind: "platform", BundleID: "com.apple.systempreferences"},
		{Name: "Aktivitetskontroll", Kind: "platform", BundleID: "com.apple.ActivityMonitor"},
	} {
		r := a.AddApp("list-1", c)
		if r.OK || !strings.Contains(r.Message, "blockeras aldrig") {
			t.Errorf("%s: %+v", c.Name, r)
		}
	}
	if r := a.AddApp("list-1", Candidate{Name: "Musik", Kind: "platform", BundleID: "com.apple.Music"}); !r.OK {
		t.Errorf("Music is an ordinary app: %+v", r)
	}
	// One that came in through the text file is shown as never blocked.
	p, _ = f.Load()
	p.Lists[0].Apps = append(p.Lists[0].Apps, core.AppRule{ID: "x", Name: "Terminal", Kind: core.KindPlatform, BundleID: "com.apple.Terminal"})
	_ = f.Save(p)
	for _, item := range a.List("list-1").AppItems {
		if item.Name == "Terminal" && (item.Robust || !strings.Contains(item.Detail, "Blockeras aldrig")) {
			t.Errorf("Terminal from the text file: %+v", item)
		}
	}
}

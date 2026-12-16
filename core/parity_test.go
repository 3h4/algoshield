package core

// Parity with the Python controller on the real Cold Turkey export. Read-only; skips
// when the export, the controller or Python is missing. Uses the same comparison
// script as the Swift app (extra_block_app/Tests/parity.py).

import (
	"encoding/json"
	"os"
	"os/exec"
	"path/filepath"
	"sort"
	"testing"
)

func TestParityWithController(t *testing.T) {
	root := filepath.Join("..", "..")
	export := filepath.Join(root, "Block Lists - common.ctbbl")
	script := filepath.Join(root, "extra_block_app", "Tests", "parity.py")
	controller := filepath.Join(root, "extra_blocker_program")
	for _, p := range []string{export, script, controller, "/usr/bin/python3"} {
		if _, err := os.Stat(p); err != nil {
			t.Skipf("missing %s", p)
		}
	}
	data, err := os.ReadFile(export)
	if err != nil {
		t.Fatal(err)
	}
	p, _, err := ImportColdTurkey(data)
	if err != nil {
		t.Fatal(err)
	}
	if v := Validate(p); len(v) != 0 {
		t.Fatalf("imported export is invalid: %v", v[:min(3, len(v))])
	}
	back, errs := ParseText(RenderText(p), p)
	if len(errs) != 0 || !sameMeaning(back, p) {
		t.Fatalf("the real lists must survive a text round trip: %v", errs)
	}
	type summary struct {
		Name           string   `json:"name"`
		Blocks         []string `json:"blocks"`
		Exceptions     []string `json:"exceptions"`
		Intervals      [][2]int `json:"intervals"`
		ColdTurkeyOnly int      `json:"coldTurkeyOnly"`
	}
	var lists []summary
	for _, l := range p.Lists {
		s := summary{Name: l.Name, Blocks: []string{}, Exceptions: []string{}, Intervals: WeekIntervals(l.Schedule), ColdTurkeyOnly: len(l.ColdTurkeyOnly)}
		for _, b := range l.Blocks {
			s.Blocks = append(s.Blocks, BaseOf(b))
		}
		for _, e := range l.Exceptions {
			s.Exceptions = append(s.Exceptions, BaseOf(e))
		}
		sort.Strings(s.Blocks)
		sort.Strings(s.Exceptions)
		if s.Intervals == nil {
			s.Intervals = [][2]int{}
		}
		lists = append(lists, s)
	}
	dir := t.TempDir()
	summaryPath := filepath.Join(dir, "summary.json")
	exportPath := filepath.Join(dir, "export.ctbbl")
	js, _ := json.Marshal(map[string]any{"lists": lists})
	if err := os.WriteFile(summaryPath, js, 0o644); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(exportPath, ExportColdTurkey(p), 0o644); err != nil {
		t.Fatal(err)
	}
	out, err := exec.Command("/usr/bin/python3", "-I", script, controller, export, summaryPath, exportPath).CombinedOutput()
	t.Logf("%s", out)
	if err != nil {
		t.Fatalf("parity with the Python controller failed: %v", err)
	}
}

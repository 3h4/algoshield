package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"sort"
	"strings"
	"testing"

	"extrablocker/locale"
)

// The other tests read the app's answers in Swedish, the language they were written in.
func TestMain(m *testing.M) {
	current = newLanguage("sv-SE")
	os.Exit(m.Run())
}

// readLang is a language's texts as the app has them: the shared ones and its own.
func readLang(t *testing.T, code string) map[string]any {
	t.Helper()
	texts := map[string]any{}
	for _, path := range []string{"../locale/lang/" + code + ".json", "frontend/lang/" + code + ".json"} {
		data, err := os.ReadFile(path)
		if err != nil {
			t.Fatalf("%s: %v", code, err)
		}
		if err := json.Unmarshal(data, &texts); err != nil {
			t.Fatalf("%s: %v", path, err)
		}
	}
	return texts
}

var placeholder = regexp.MustCompile(`\{\w+\}`)

func placeholders(v any) []string {
	var all []string
	switch x := v.(type) {
	case string:
		all = placeholder.FindAllString(x, -1)
	case map[string]any:
		for _, f := range x {
			all = append(all, placeholders(f)...)
		}
	}
	slices.Sort(all)
	return slices.Compact(all)
}

// Every language has every key English has, and nothing else, with the same things
// to fill in, the plural forms the language needs, and no semicolons or dashes.
func TestEveryLanguageHasEveryKey(t *testing.T) {
	en := readLang(t, "en")
	if len(locale.Languages) != 15 || locale.Languages[0] != "en" {
		t.Fatalf("want 15 languages with English first: %v", locale.Languages)
	}
	files, _ := filepath.Glob("frontend/lang/*.json")
	if len(files) != len(locale.Languages) {
		t.Errorf("%d language files for %d languages", len(files), len(locale.Languages))
	}
	for _, code := range locale.Languages {
		texts := readLang(t, code)
		var missing, extra []string
		for k := range en {
			if _, ok := texts[k]; !ok {
				missing = append(missing, k)
			}
		}
		for k := range texts {
			if _, ok := en[k]; !ok {
				extra = append(extra, k)
			}
		}
		sort.Strings(missing)
		sort.Strings(extra)
		if len(missing) > 0 {
			t.Errorf("%s is missing %d keys: %v", code, len(missing), missing)
		}
		if len(extra) > 0 {
			t.Errorf("%s has keys English does not: %v", code, extra)
		}
		for k, v := range texts {
			if _, ok := en[k]; !ok {
				continue
			}
			if got, want := placeholders(v), placeholders(en[k]); !slices.Equal(got, want) && k != "time.12h" && k != "time.hour12" {
				t.Errorf("%s %s fills in %v, English %v", code, k, got, want)
			}
			forms := map[string]string{"": ""}
			switch x := v.(type) {
			case string:
				forms = map[string]string{"": x}
			case map[string]any:
				forms = map[string]string{}
				for f, s := range x {
					str, _ := s.(string)
					forms[f] = str
					if !slices.Contains([]string{"zero", "one", "two", "few", "many", "other"}, f) {
						t.Errorf("%s %s: no plural form is called %q", code, k, f)
					}
				}
				for _, f := range locale.PluralForms(code) {
					if _, ok := x[f]; !ok {
						t.Errorf("%s %s needs the plural form %q", code, k, f)
					}
				}
			default:
				t.Errorf("%s %s is neither a text nor plural forms", code, k)
			}
			for f, s := range forms {
				if s == "" && k != "lang.machine" {
					t.Errorf("%s %s %s is empty", code, k, f)
				}
				if strings.ContainsAny(s, ";；–—") {
					t.Errorf("%s %s has a semicolon or a dash: %q", code, k, s)
				}
			}
		}
		// The languages translated by machine say so. Swedish and English are written by hand.
		machine, _ := texts["lang.machine"].(string)
		if handWritten := code == "en" || code == "sv"; handWritten != (machine == "") {
			t.Errorf("%s: lang.machine is %q", code, machine)
		}
	}
}

// Every key the code asks for is in English, the language under all others.
func TestEveryKeyInTheCodeExists(t *testing.T) {
	en := readLang(t, "en")
	var keys []string
	families := map[string]bool{}
	for k := range en {
		families[strings.SplitN(k, ".", 2)[0]] = true
	}
	goFiles, _ := filepath.Glob("*.go")
	jsFiles, _ := filepath.Glob("frontend/*.js")
	goKey := regexp.MustCompile(`\bT\("([\w.-]+)"`)
	jsKey := regexp.MustCompile(`\btx?\('([\w.-]+)'`)
	for _, f := range append(goFiles, jsFiles...) {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		data, _ := os.ReadFile(f)
		re := goKey
		if strings.HasSuffix(f, ".js") {
			re = jsKey
		}
		for _, m := range re.FindAllStringSubmatch(string(data), -1) {
			if !strings.HasSuffix(m[1], ".") { // a family, filled in below
				keys = append(keys, m[1])
			}
		}
		// Keys chosen in the interface, t(x ? 'a.b' : 'c.d'): any quoted text that starts
		// like the keys of a family does.
		if strings.HasSuffix(f, ".js") {
			for _, m := range regexp.MustCompile(`'([a-z]+)\.([A-Za-z][\w.-]*)'`).FindAllStringSubmatch(string(data), -1) {
				if families[m[1]] {
					keys = append(keys, m[1]+"."+m[2])
				}
			}
		}
	}
	for d := 0; d < 7; d++ {
		for _, f := range []string{"day.", "dayIn.", "dayMin."} {
			keys = append(keys, f+string(rune('0'+d)))
		}
	}
	for _, c := range []string{"red", "brown", "indigo", "teal", "green", "blue", "pink", "grey"} {
		keys = append(keys, "color."+c)
	}
	for _, p := range []string{"overview", "sites", "apps", "schedule", "dns", "text"} {
		keys = append(keys, "page."+p)
	}
	for _, c := range []string{"waiting", "not-installed", "not-yet", "all-browsers", "registry", "trying", "anchor-loaded", "table-loaded", "rules-present", "installed-admin", "installed-root", "browser", "firewall"} {
		keys = append(keys, "check."+c)
	}
	for _, c := range []string{"practice", "no-answer", "resolver-down"} {
		keys = append(keys, "detail."+c)
	}
	for _, c := range []string{"list-removed", "removes-blocks", "adds-exceptions", "removes-exceptions", "unblocks-apps", "paused", "schedule-less", "schedule-changed", "adds-broad", "new-list-broad"} {
		keys = append(keys, "reason."+c)
	}
	for _, c := range []string{"empty", "whitespace", "path", "internal-wildcard"} {
		keys = append(keys, "rule."+c)
	}
	keys = append(keys, "time.am", "time.pm", "time.12h", "sched.period", "sched.periodNext")
	for _, k := range keys {
		if _, ok := en[k]; !ok {
			t.Errorf("the code asks for %q, which en.json does not have", k)
		}
	}
}

// The computer's language and region decide the texts, the clock and the week.
func TestLanguageFollowsTheComputer(t *testing.T) {
	defer func() { current = newLanguage("sv-SE") }()
	for _, c := range []struct {
		tag, code, dir string
		hour12         bool
		first          int
		clock          string
	}{
		{"en", "en", "ltr", true, 0, "9:05 PM"},
		{"en-GB", "en", "ltr", false, 1, "21:05"},
		{"en_US.UTF-8", "en", "ltr", true, 0, "9:05 PM"},
		{"sv-SE", "sv", "ltr", false, 1, "21:05"},
		{"ar-EG", "ar", "rtl", true, 6, ""},
		{"ur-PK", "ur", "rtl", true, 0, ""},
		{"zh-Hant-TW", "zh", "ltr", true, 0, ""},
		{"zh-CN", "zh", "ltr", false, 1, "21:05"},
		{"es-MX", "es", "ltr", true, 0, ""},
		{"de-AT", "de", "ltr", false, 1, "21:05"},
		{"ja-JP", "ja", "ltr", false, 0, "21:05"},
		{"fi-FI", "en", "ltr", false, 1, "21:05"},
		{"nb-NO", "en", "ltr", false, 1, "21:05"},
		{"", "en", "ltr", true, 0, "9:05 PM"},
	} {
		current = newLanguage(c.tag)
		l := lang()
		if l.Code != c.code || l.Dir != c.dir || l.Hour12 != c.hour12 || l.FirstDay != c.first {
			t.Errorf("%q: %s %s 12h=%v first=%d", c.tag, l.Code, l.Dir, l.Hour12, l.FirstDay)
		}
		if c.clock != "" && Clock(21*60+5) != c.clock {
			t.Errorf("%q: 21:05 is %q", c.tag, Clock(21*60+5))
		}
		if T("page.overview") == "page.overview" {
			t.Errorf("%q has no texts", c.tag)
		}
	}
	current = newLanguage("en-US")
	if got := T("msg.unlocked", "n", 1); got != "Unlocked for 1 minute." {
		t.Errorf("one: %q", got)
	}
	if got := T("msg.unlocked", "n", 15); got != "Unlocked for 15 minutes." {
		t.Errorf("other: %q", got)
	}
	if got := describeDays([]int{1, 2, 3, 4, 5}); got != "Weekdays" {
		t.Errorf("weekdays: %q", got)
	}
	if got := describeDays([]int{0, 1, 2, 3}); got != "Sun-Wed" {
		t.Errorf("a run from Sunday, which starts the week here: %q", got)
	}
	current = newLanguage("ru")
	for n, want := range map[int]string{1: "one", 3: "few", 5: "many", 11: "many", 21: "one", 22: "few"} {
		if got := locale.PluralForm("ru", n); got != want {
			t.Errorf("ru %d: %s, want %s", n, got, want)
		}
	}
	for n, want := range map[int]string{0: "zero", 1: "one", 2: "two", 3: "few", 11: "many", 100: "other"} {
		if got := locale.PluralForm("ar", n); got != want {
			t.Errorf("ar %d: %s, want %s", n, got, want)
		}
	}
}

// The picker offers the computer's language and then the 15 by their own names, in
// the website's order. A language chosen without a region keeps the computer's, so
// the clock and the week stay as the computer has them, and a whole tag (the
// preview's ?lang=) keeps its own. The window's menu and what Go writes follow.
func TestPickerChoosesTheLanguage(t *testing.T) {
	defer func() { current = newLanguage("sv-SE") }()
	t.Setenv("EXTRABLOCKER_LANG", "en-GB") // the computer's language and region
	a := NewApp()
	a.newMenu() // in Swedish, the language of the tests
	if len(a.menu.texts) != 7 {
		t.Fatalf("the menu has %d texts of its own, want View, its two layouts, Appearance and its three choices", len(a.menu.texts))
	}
	view := func() string {
		for item, key := range a.menu.texts {
			if key == "menu.view" {
				return item.Label
			}
		}
		return ""
	}
	if view() != "Visa" {
		t.Errorf("the menu starts in the language in use: %q", view())
	}
	for _, c := range []struct {
		choice, code, tag, dir string
		hour12                 bool
		first                  int
	}{
		{"", "en", "en-GB", "ltr", false, 1},   // the computer's
		{"de", "de", "de-GB", "ltr", false, 1}, // with the computer's region
		{"en", "en", "en-GB", "ltr", false, 1}, // English chosen keeps the computer's clock and week
		{"ar", "ar", "ar-GB", "rtl", true, 1},
		{"ar-EG", "ar", "ar-EG", "rtl", true, 6}, // a whole tag keeps its own region
	} {
		l := a.SetLanguage(c.choice)
		if l.Code != c.code || l.Tag != c.tag || l.Dir != c.dir || l.Hour12 != c.hour12 || l.FirstDay != c.first || l.System != "en" {
			t.Errorf("%q: %s %s %s 12h=%v first=%d computer=%s", c.choice, l.Code, l.Tag, l.Dir, l.Hour12, l.FirstDay, l.System)
		}
		texts := readLang(t, c.code)
		if T("page.overview") != texts["page.overview"] {
			t.Errorf("%q: Go writes %q", c.choice, T("page.overview"))
		}
		if view() != texts["menu.view"] {
			t.Errorf("%q: the menu says %q", c.choice, view())
		}
		for item, key := range a.menu.texts {
			if item.Label != texts[key] {
				t.Errorf("%q: %s in the menu is %q", c.choice, key, item.Label)
			}
		}
	}
	l := a.Language()
	if l.System != "en" || len(l.Choices) != len(locale.Languages) || l.Choices[0].Name != "English" || l.Choices[1].Name != "Svenska" {
		t.Fatalf("the computer's language and the choices: %s %v", l.System, l.Choices)
	}
	names := map[string]bool{}
	for i, c := range l.Choices {
		if c.Code != locale.Languages[i] || c.Name == "" || names[c.Name] {
			t.Errorf("choice %d: %+v", i, c)
		}
		names[c.Name] = true
	}
	// A computer without a region gives a chosen language none either.
	t.Setenv("EXTRABLOCKER_LANG", "sv")
	if l := a.SetLanguage("en"); l.Tag != "en" || !l.Hour12 || l.FirstDay != 0 || l.System != "sv" {
		t.Errorf("English on a computer in Swedish without a region: %s 12h=%v first=%d computer=%s", l.Tag, l.Hour12, l.FirstDay, l.System)
	}
	// The apps on the computer are read once, and their details follow the language.
	a.apps = []Candidate{{Name: "Steam", Path: "/Applications/CrossOver/Steam.app", Kind: "path"}}
	for _, code := range []string{"en", "de"} {
		a.SetLanguage(code)
		if got, want := a.InstalledApps()[0].Detail, readLang(t, code)["app.path"]; got != want {
			t.Errorf("%s: the app's detail is %q, want %q", code, got, want)
		}
	}
	if a.apps[0].Detail != "" {
		t.Error("the apps as read once must stay as they were read")
	}
}

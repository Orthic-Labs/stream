package ux

// Controls of the shared engine (runtime_test.go) on a made-up page. They show that the engine can fail; they say nothing
// about Stream. Each starts nothing and needs no app.

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/bogusyogi/rightkit/qa/go/rightctl"
)

// fakePage shows texts by selector; click runs what the page does.
type fakePage struct {
	shown map[string][]string
	click map[string]func()
}

func (f *fakePage) Dom(selector string, _ ...string) []rightctl.Match {
	var all []rightctl.Match
	for _, text := range f.shown[selector] {
		all = append(all, rightctl.Match{Text: text, Visible: true, Box: rightctl.Box{Width: 480, Height: 270}})
	}
	return all
}
func (f *fakePage) Nth(selector string, n int, ok func(string) bool) (rightctl.Match, bool) {
	for _, m := range f.Dom(selector) {
		if ok(m.Text) {
			if n == 0 {
				return m, true
			}
			n--
		}
	}
	return rightctl.Match{}, false
}
func (f *fakePage) Texts(selector string) []string { return f.shown[selector] }
func (f *fakePage) Screenshot(string)              {}
func (f *fakePage) Click(selector string) {
	if f.click[selector] != nil {
		f.click[selector]()
	}
}
func (f *fakePage) ClickIn(_, selector, _ string, _ int, _ func(string) bool) { f.Click(selector) }
func (f *fakePage) Write(string)                                              {}
func (f *fakePage) Key(string)                                                {}
func (f *fakePage) FocusByTab(string)                                         {}
func (f *fakePage) Drag(_, _ rightctl.Match)                                  {}
func (f *fakePage) Wheel(string, float64)                                     {}
func (f *fakePage) Restart()                                                  {}
func (f *fakePage) RequireHealth()                                            {}
func (f *fakePage) Until(string, time.Duration, func() bool)                  {}

type stopped string
type stopper struct{}

func (stopper) Fatalf(format string, a ...any) { panic(stopped(fmt.Sprintf(format, a...))) }

// play runs one step on a page and returns why it failed, "" for a pass, and what was written down.
func play(t *testing.T, page *fakePage, setup bool, st step) (failure, written string) {
	t.Helper()
	old := targets
	targets = map[string]target{"button": {css: "button"}, "title": {css: "h1"}, "clock": {css: "time"}, "row": {css: "li", text: "Direct", match: "is", via: "more"}}
	name := filepath.Join(t.TempDir(), "observations.jsonl")
	file, err := os.Create(name)
	if err != nil {
		t.Fatal(err)
	}
	defer func() {
		targets = old
		file.Close()
		raw, _ := os.ReadFile(name)
		written = string(raw)
		if r := recover(); r != nil {
			s, ok := r.(stopped)
			if !ok {
				panic(r)
			}
			failure = string(s)
		}
	}()
	p := &player{t: stopper{}, s: page, id: "UX-000", log: file, kept: map[string]string{"was": "Film"}}
	p.step(1, setup, st)
	return "", ""
}

func TestEngineControls(t *testing.T) {
	page := func(effect func(*fakePage)) *fakePage {
		f := &fakePage{shown: map[string][]string{"button": {"Open"}, "h1": {"Home"}, "time": {"0:05 / 9:56"}, "html": {"x"}}, click: map[string]func(){}}
		f.click["button"] = func() { effect(f) }
		return f
	}
	opens := func(f *fakePage) { f.shown["h1"] = []string{"Film"} }
	nothing := func(*fakePage) {}
	click := func(o see) step { o.outcome, o.withinS = true, 1; return step{"click", "button", "", "", []see{o}} }
	for name, c := range map[string]struct {
		effect func(*fakePage)
		st     step
		want   string
	}{
		"the promised title shows":        {opens, click(see{check: "text_is", target: "title", value: "Film"}), ""},
		"a dead button":                   {nothing, click(see{check: "text_is", target: "title", value: "Film"}), "OUTCOME:"},
		"another title":                   {func(f *fakePage) { f.shown["h1"] = []string{"Films"} }, click(see{check: "text_is", target: "title", value: "Film"}), "OUTCOME:"},
		"true before the action":          {nothing, click(see{check: "text_is", target: "title", value: "Home"}), "PROVES NOTHING:"},
		"allowed to be true before":       {nothing, click(see{check: "text_is", target: "title", value: "Home", already: "still shown"}), ""},
		"the title is gone":               {func(f *fakePage) { f.shown["h1"] = nil }, click(see{check: "absent", target: "title"}), ""},
		"the title stays":                 {nothing, click(see{check: "absent", target: "title"}), "OUTCOME:"},
		"the clock moves on":              {func(f *fakePage) { f.shown["time"] = []string{"1:10 / 9:56"} }, click(see{check: "clock_past", target: "clock", value: "60"}), ""},
		"the clock stands still":          {nothing, click(see{check: "clock_past", target: "clock", value: "60"}), "OUTCOME:"},
		"the film's length is no clock":   {func(f *fakePage) { f.shown["time"] = []string{"0:06 / 9:56"} }, click(see{check: "clock_past", target: "clock", value: "60"}), "OUTCOME:"},
		"no wanted state":                 {nothing, click(see{check: "state", target: "button", value: "pressed"}), "OUTCOME:"},
		"a flash does not count as stays": {func(f *fakePage) { f.shown["h1"] = nil }, click(see{check: "stays_visible", target: "title", forS: 1}), "OUTCOME:"},
		"a small window":                  {nothing, click(see{check: "window_at_least", value: "960x560"}), "OUTCOME:"},
		"an extra click never helps an outcome": {func(f *fakePage) {
			f.shown["more"] = []string{"Show all"}
			f.click["more"] = func() { f.shown["li"] = []string{"Direct"} }
		}, click(see{check: "visible", target: "row"}), "OUTCOME:"},
	} {
		t.Run(name, func(t *testing.T) {
			got, written := play(t, page(c.effect), false, c.st)
			if c.want == "" && got != "" || !strings.HasPrefix(got, c.want) {
				t.Fatalf("failure %q, want %q", got, c.want)
			}
			if !strings.Contains(written, `"phase"`) {
				t.Fatal("nothing was written down")
			}
		})
	}
	actWithin = 1
	defer func() { actWithin = 30 }()
	t.Run("a missing control in setup is not the product's failure", func(t *testing.T) {
		f := page(nothing)
		f.shown["button"] = nil
		if got, _ := play(t, f, true, step{"click", "button", "", "", nil}); !strings.HasPrefix(got, "SETUP:") {
			t.Fatalf("failure %q", got)
		}
	})
}

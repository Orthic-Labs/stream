// Package uxplay plays generated user-flow journeys: it does what a step says through right-ctl, looks at what the window
// shows, writes down every observation, and only then decides. It names no screen or control of the app.
package uxplay

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/Orthic-Labs/stream/qa/internal/streamapp"
	"github.com/bogusyogi/rightkit/qa/go/journeys"
	"github.com/bogusyogi/rightkit/qa/go/rightctl"
)

type target struct {
	css, text, match string
	nth              int
	via              string
}
type entry struct{ when, click string }

// Map is where the flows' targets are in the app, and the screens it puts before its main page. It holds no expectation.
type Map struct {
	targets map[string]target
	entries []entry
}

// NewMap is an empty Map.
func NewMap() *Map { return &Map{targets: map[string]target{}} }

// Target adds one target: a selector, an optional text its matches must have, which of them, and a click that reveals it.
func (m *Map) Target(name, css, text, match string, nth int, via string) *Map {
	m.targets[name] = target{css, text, match, nth, via}
	return m
}

// Entry adds a screen before the main page: click is pressed while when shows.
func (m *Map) Entry(when, click string) *Map {
	m.entries = append(m.entries, entry{when, click})
	return m
}

// Step is one user action and what is seen after it.
type Step = step

// See is one observation.
type See = see

// Do makes a Step.
func Do(action, target, to, value string, see ...See) Step {
	return step{action, target, to, value, see}
}

// Sees makes a See. outcome marks what the flow exists to prove; already says why it may be true before the action.
func Sees(check, target, value string, forS, withinS int, outcome bool, already string) See {
	return see{check, target, value, forS, withinS, outcome, already}
}

type see struct {
	check, target, value string
	forS, withinS        int
	outcome              bool
	already              string
}
type step struct {
	action, target, to, value string
	see                       []see
}

// record is one observation as it was made. The verdict of a flow is never written here.
type record struct {
	Flow     string `json:"flow"`
	Step     int    `json:"step"`
	Phase    string `json:"phase"` // setup, before, after
	Action   string `json:"action,omitempty"`
	Check    string `json:"check,omitempty"`
	Target   string `json:"target,omitempty"`
	Expected string `json:"expected,omitempty"`
	Observed string `json:"observed"`
	Holds    bool   `json:"holds"`
	At       string `json:"at"`
}

// session is the part of rightctl.Session a step uses, so engine_test.go can check this file without an app.
type session interface {
	Dom(selector string, styles ...string) []rightctl.Match
	Nth(selector string, n int, ok func(string) bool) (rightctl.Match, bool)
	Texts(selector string) []string
	Screenshot(name string)
	Click(selector string)
	ClickIn(container, selector, what string, n int, ok func(string) bool)
	Write(text string)
	Key(key string)
	FocusByTab(selector string)
	Drag(from, to rightctl.Match)
	Wheel(container string, dy float64)
	Restart()
	RequireHealth()
	Until(what string, limit time.Duration, done func() bool)
}

type player struct {
	m    *Map
	t    interface{ Fatalf(string, ...any) }
	s    session
	id   string
	log  *os.File
	kept map[string]string
}

func (p *player) write(r record) {
	r.Flow, r.At = p.id, time.Now().UTC().Format(time.RFC3339Nano)
	line, err := json.Marshal(r)
	if err == nil {
		_, err = p.log.Write(append(line, '\n'))
	}
	if err != nil {
		p.t.Fatalf("EVIDENCE: %v", err)
	}
}

// Run plays one flow on a new profile. The first setup steps only bring the app to the flow's start.
func Run(t *testing.T, suite *rightctl.Suite, m *Map, id string, setup int, steps ...Step) {
	t.Helper()
	journeys.Gate(t, streamapp.Arm, "the private tester was not asked for")
	s, _ := suite.Session(t, id)
	s.RequireHealth()
	t.Cleanup(func() {
		failed := t.Failed()
		s.Restart()
		s.RequireHealth()
		s.Until("the app shows its page again", 60*time.Second, func() bool { return strings.TrimSpace(strings.Join(s.Texts("body"), "")) != "" })
		if failed {
			s.RecoveryVerified()
		} else {
			s.BaselineVerified()
		}
	})
	file, err := os.Create(filepath.Join(s.Evidence(), "observations.jsonl"))
	if err != nil {
		t.Fatalf("EVIDENCE: %v", err)
	}
	defer file.Close()
	p := &player{m: m, t: t, s: s, id: id, log: file, kept: map[string]string{}}
	p.enter()
	for i, st := range steps {
		p.step(i+1, i < setup, st)
	}
}

// enter passes the screens the app puts before its main page. Each press is written down.
func (p *player) enter() {
	if len(p.m.entries) == 0 {
		return
	}
	shown := func(css string) bool { _, ok := p.s.Nth(css, 0, rightctl.AnyText); return ok }
	any := func() bool {
		for _, e := range p.m.entries {
			if shown(e.when) {
				return true
			}
		}
		return false
	}
	p.s.Until("the app shows its page", 60*time.Second, func() bool { return strings.TrimSpace(strings.Join(p.s.Texts("body"), "")) != "" })
	_ = rightctl.Within("a screen before the main page", 3*time.Second, any)
	for range 10 {
		pressed := false
		for _, e := range p.m.entries {
			if shown(e.when) && shown(e.click) {
				p.picture(0, 0)
				p.s.Click(e.click)
				p.write(record{Phase: "setup", Action: "entry " + e.click, Observed: "done", Holds: true})
				pressed = true
				time.Sleep(500 * time.Millisecond)
			}
		}
		if !pressed {
			return
		}
	}
	p.t.Fatalf("SETUP: the screens before the main page do not end")
}

// reveal makes the one extra click the real app needs before a target shows.
func (p *player) reveal(name string) {
	via := p.m.targets[name].via
	if via == "" || len(p.shown(name, "")) > 0 {
		return
	}
	if _, ok := p.s.Nth(via, 0, rightctl.AnyText); !ok {
		return
	}
	p.s.ClickIn("", via, "the way to "+name, 0, rightctl.AnyText)
	p.write(record{Phase: "setup", Action: "via " + via, Target: name, Observed: "done", Holds: true})
}

func (p *player) step(n int, setup bool, st step) {
	kind, phase := "OUTCOME", "after"
	if setup {
		kind, phase = "SETUP", "setup"
	}
	// An outcome that is already there before the action would pass whatever the action did.
	for _, o := range st.see {
		if !o.outcome || o.already != "" || o.check == "picture" || strings.HasPrefix(o.check, "stays_") {
			continue
		}
		holds, observed := p.look(o)
		p.write(record{Step: n, Phase: "before", Check: o.check, Target: o.target, Expected: o.value, Observed: observed, Holds: holds})
		if holds {
			p.picture(n, 0)
			p.t.Fatalf("PROVES NOTHING: step %d: %s %s %q was already true before %s", n, o.check, o.target, o.value, st.action)
		}
	}
	p.act(n, setup, st)
	p.write(record{Step: n, Phase: phase, Action: strings.TrimSpace(strings.Join([]string{st.action, st.target, st.to, st.value}, " ")), Observed: "done", Holds: true})
	for j, o := range st.see {
		if o.check == "picture" {
			p.picture(n, j+1)
			p.write(record{Step: n, Phase: phase, Check: o.check, Expected: o.value, Observed: "saved for a person to answer"})
			continue
		}
		if !o.outcome && o.target != "" && !strings.Contains(o.check, "absent") {
			p.reveal(o.target)
		}
		holds, observed := p.await(o)
		p.write(record{Step: n, Phase: phase, Check: o.check, Target: o.target, Expected: o.value, Observed: observed, Holds: holds})
		if !holds {
			p.picture(n, 0)
			p.t.Fatalf("%s: step %d, after %s %s: expected %s %s %q within %d s; observed %s", kind, n, st.action, st.target, o.check, o.target, o.value, o.withinS, observed)
		}
		if o.outcome {
			p.picture(n, j+1)
		}
	}
}

func (p *player) picture(n, j int) { p.s.Screenshot(fmt.Sprintf("step-%02d-%d", n, j)) }

// await polls until the observation holds or its time is up. A stays_ check must hold all the time.
func (p *player) await(o see) (holds bool, observed string) {
	if strings.HasPrefix(o.check, "stays_") {
		for end := time.Now().Add(time.Duration(o.forS) * time.Second); ; time.Sleep(200 * time.Millisecond) {
			if holds, observed = p.look(o); !holds || time.Now().After(end) {
				return holds, observed
			}
		}
	}
	for end := time.Now().Add(time.Duration(o.withinS) * time.Second); ; time.Sleep(200 * time.Millisecond) {
		if holds, observed = p.look(o); holds || time.Now().After(end) {
			return holds, observed
		}
	}
}

func (g target) fits(text string) bool {
	text = strings.Join(strings.Fields(text), " ")
	switch g.match {
	case "is":
		return text == g.text
	case "contains":
		return strings.Contains(text, g.text)
	case "starts":
		return strings.HasPrefix(text, g.text)
	}
	return true
}

// shown is the visible elements of a target, in page order, from its n-th on. extra narrows the selector.
func (p *player) shown(name, extra string) (found []rightctl.Match) {
	g, ok := p.m.targets[name]
	if !ok {
		p.t.Fatalf("BINDING: no target %s", name)
	}
	css := g.css
	if extra != "" {
		css = ":is(" + css + ")" + extra
	}
	for _, m := range p.s.Dom(css) {
		if m.Visible && m.Box.Width > 0 && m.Box.Height > 0 && g.fits(m.Text) {
			found = append(found, m)
		}
	}
	if g.nth > 0 {
		if len(found) <= g.nth {
			return nil
		}
		return found[g.nth : g.nth+1]
	}
	return found
}

// reading is everything the matches say: the value of a field or slider, else its text.
func reading(found []rightctl.Match) string {
	var all []string
	for _, m := range found {
		if m.State.Value != nil {
			all = append(all, *m.State.Value)
		} else {
			all = append(all, strings.Join(strings.Fields(m.Text), " "))
		}
	}
	return strings.Join(all, " | ")
}

var stateSelector = map[string]string{
	"pressed": `[aria-pressed="true"]`, "not_pressed": `[aria-pressed="false"]`,
	"checked": `:is(:checked,[aria-checked="true"])`, "not_checked": `:not(:checked,[aria-checked="true"])`,
	"selected":     `:is([aria-selected="true"],[aria-current]:not([aria-current="false"]),[aria-pressed="true"])`,
	"not_selected": `:not([aria-selected="true"],[aria-current]:not([aria-current="false"]),[aria-pressed="true"])`,
	"focused":      `:is(:focus,:focus-within)`, "disabled": `:is(:disabled,[aria-disabled="true"])`, "enabled": `:not(:disabled,[aria-disabled="true"])`,
}

var clock = regexp.MustCompile(`\d+(?::\d\d)+`)

func seconds(text string) (int, bool) {
	c := clock.FindString(text)
	total := 0
	for _, part := range strings.Split(c, ":") {
		n, err := strconv.Atoi(part)
		if err != nil {
			return 0, false
		}
		total = total*60 + n
	}
	return total, true
}

func brief(s string) string {
	s = strings.Join(strings.Fields(s), " ")
	if len(s) > 200 {
		s = strings.ToValidUTF8(s[:200], "") + "..."
	}
	return s
}

// look makes one observation now.
func (p *player) look(o see) (holds bool, observed string) {
	if strings.HasPrefix(o.check, "window_at") {
		page := p.s.Dom("html")
		if len(page) == 0 {
			return false, "no page"
		}
		w, h := page[0].Box.Width, page[0].Box.Height
		ws, hs, _ := strings.Cut(o.value, "x")
		ww, _ := strconv.ParseFloat(ws, 64)
		hh, _ := strconv.ParseFloat(hs, 64)
		observed = fmt.Sprintf("%.0fx%.0f", w, h)
		if o.check == "window_at_least" {
			return w >= ww-2 && h >= hh-2, observed
		}
		return w <= ww+2 && h <= hh+2, observed
	}
	extra := ""
	if o.check == "state" {
		extra = stateSelector[o.value]
	}
	found := p.shown(o.target, extra)
	texts := make([]string, len(found))
	for i, m := range found {
		texts[i] = strings.Join(strings.Fields(m.Text), " ")
	}
	observed = fmt.Sprintf("%d shown", len(found))
	if len(texts) > 0 {
		observed += ": " + brief(strings.Join(texts, " | "))
	}
	number, _ := strconv.Atoi(o.value)
	first := ""
	if len(texts) > 0 {
		first = texts[0]
	}
	switch o.check {
	case "visible", "stays_visible", "state":
		return len(found) > 0, observed
	case "absent", "stays_absent":
		return len(found) == 0, observed
	case "count_at_least":
		return len(found) >= number, observed
	case "first_contains":
		return strings.Contains(first, o.value), observed
	case "text_contains", "text_is":
		for _, text := range texts {
			if text == o.value || o.check == "text_contains" && strings.Contains(text, o.value) {
				return true, observed
			}
		}
		return false, observed
	case "value_is":
		for _, m := range found {
			if m.State.Value != nil {
				return *m.State.Value == o.value, "value " + brief(*m.State.Value)
			}
		}
		return false, observed + ", no value"
	case "differs_from", "same_as":
		was, ok := p.kept[o.value]
		if !ok || len(found) == 0 {
			return false, observed + ", nothing to compare"
		}
		now := reading(found)
		return (now == was) == (o.check == "same_as"), brief(now) + "; was " + brief(was)
	case "clock_past", "clock_before":
		at, ok := seconds(first)
		if !ok {
			return false, observed + ", no clock"
		}
		return (o.check == "clock_past" && at > number) || (o.check == "clock_before" && at < number), fmt.Sprintf("%d s (%s)", at, brief(first))
	}
	p.t.Fatalf("GENERATOR: unknown check %s", o.check)
	return false, ""
}

// actWithin is how many seconds the thing the user acts on may take to show. Only engine_test.go shortens it.
var actWithin = 30

// ready waits for the thing the user acts on.
func (p *player) ready(n int, setup bool, name string) rightctl.Match {
	p.reveal(name)
	holds, _ := p.await(see{check: "visible", target: name, withinS: actWithin})
	if !holds {
		kind := "ACTION"
		if setup {
			kind = "SETUP"
		}
		p.picture(n, 0)
		p.write(record{Step: n, Phase: "before", Check: "can act on", Target: name, Observed: fmt.Sprintf("not on the screen within %d s", actWithin)})
		p.t.Fatalf("%s: step %d: %s is not on the screen within %d s", kind, n, name, actWithin)
	}
	return p.shown(name, "")[0]
}

func (p *player) act(n int, setup bool, st step) {
	click := func(name string) {
		p.ready(n, setup, name)
		g := p.m.targets[name]
		p.s.ClickIn("", g.css, name, g.nth, g.fits)
	}
	switch st.action {
	case "none":
	case "click":
		click(st.target)
	case "type":
		click(st.target)
		// A user replaces what the field holds.
		p.s.Key(rightctl.Chord("a"))
		// A piece at a time: a long burst can outrun a web view.
		for _, piece := range strings.SplitAfter(st.value, "/") {
			p.s.Write(piece)
		}
	case "key":
		key := st.value
		if rest, ok := strings.CutPrefix(key, "primary+"); ok {
			key = rightctl.Chord(rest)
		}
		p.s.Key(key)
	case "choose":
		// A native list's menu belongs to the system, so it is chosen by keyboard, as a keyboard user does.
		p.ready(n, setup, st.target)
		p.s.FocusByTab(p.m.targets[st.target].css)
		p.s.Write(rightctl.OptionKeys(st.value))
	case "drag":
		p.s.Drag(p.ready(n, setup, st.target), p.ready(n, setup, st.to))
	case "scroll":
		p.ready(n, setup, st.target)
		dy, _ := strconv.ParseFloat(st.value, 64)
		p.s.Wheel(p.m.targets[st.target].css, dy)
	case "restart_app":
		p.s.Restart()
		p.s.RequireHealth()
		p.enter()
	case "remember":
		p.ready(n, setup, st.target)
		p.kept[st.value] = reading(p.shown(st.target, ""))
	case "wait":
		seconds, _ := strconv.Atoi(st.value)
		time.Sleep(time.Duration(seconds) * time.Second)
	default:
		p.t.Fatalf("GENERATOR: unknown action %s", st.action)
	}
}

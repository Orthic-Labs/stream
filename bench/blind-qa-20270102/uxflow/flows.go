package main

import (
	"encoding/json"
	"fmt"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strconv"
	"strings"
)

type cite struct {
	File string `json:"file"`
	Line int    `json:"line"`
	Says string `json:"says"`
}
type do struct {
	Action string `json:"action"`
	Target string `json:"target,omitempty"`
	To     string `json:"to,omitempty"`
	Value  string `json:"value,omitempty"`
}
type see struct {
	Check   string `json:"check"`
	Target  string `json:"target,omitempty"`
	Value   string `json:"value,omitempty"`
	ForS    int    `json:"for_s,omitempty"`
	WithinS int    `json:"within_s,omitempty"`
	Outcome bool   `json:"outcome,omitempty"`
	Already string `json:"already,omitempty"`
}
type step struct {
	Do     do     `json:"do"`
	See    []see  `json:"see"`
	Screen string `json:"screen,omitempty"`
}
type flow struct {
	ID           string   `json:"id"`
	Title        string   `json:"title"`
	Actor        string   `json:"actor"`
	Status       string   `json:"status"`
	Kind         string   `json:"kind"`
	Goal         string   `json:"goal"`
	Provenance   []cite   `json:"provenance"`
	Requirements []string `json:"requirements"`
	DependsOn    []string `json:"depends_on"`
	Platforms    []string `json:"platforms"`
	Start        struct {
		Screen string `json:"screen"`
		State  string `json:"state"`
	} `json:"start"`
	Setup    []string `json:"setup"`
	Steps    []step   `json:"steps"`
	Question string   `json:"question,omitempty"`
	Hold     string   `json:"hold,omitempty"`
}
type document struct {
	Schema  string `json:"schema"`
	Product string `json:"product"`
	Actors  []struct {
		ID       string `json:"id"`
		Describe string `json:"describe"`
	} `json:"actors"`
	Screens []struct {
		ID     string `json:"id"`
		Name   string `json:"name"`
		Source string `json:"source"`
	} `json:"screens"`
	Targets []struct {
		ID       string `json:"id"`
		Screen   string `json:"screen"`
		Describe string `json:"describe"`
	} `json:"targets"`
	Requirements []struct {
		ID         string `json:"id"`
		Text       string `json:"text"`
		Provenance []cite `json:"provenance"`
		Uncovered  string `json:"uncovered,omitempty"`
	} `json:"requirements"`
	Blocks []struct {
		ID       string `json:"id"`
		Describe string `json:"describe"`
		Steps    []step `json:"steps"`
	} `json:"blocks"`
	Flows []flow `json:"flows"`
}

// What the runner can do today. A word outside these holds the flow that uses it; it is never replaced.
var (
	can = map[string]string{ // action -> the fields it needs
		"none": "", "click": "target", "type": "target value", "key": "value", "choose": "target value",
		"drag": "target to", "scroll": "target value", "restart_app": "", "remember": "target value", "wait": "value",
	}
	sees = map[string]string{
		"visible": "target", "absent": "target", "count_at_least": "target value", "text_contains": "target value",
		"text_is": "target value", "first_contains": "target value", "value_is": "target value", "state": "target value",
		"stays_visible": "target for_s", "stays_absent": "target for_s", "differs_from": "target value", "same_as": "target value",
		"clock_past": "target value", "clock_before": "target value", "window_at_least": "value", "window_at_most": "value", "picture": "value",
	}
	keys   = regexp.MustCompile(`^((alt|shift|primary)\+)?(space|escape|enter|tab|left|right|up|down|[a-z]|[0-9])$`)
	states = []string{"pressed", "not_pressed", "checked", "not_checked", "selected", "not_selected", "focused", "disabled", "enabled"}
	whole  = regexp.MustCompile(`^-?[0-9]+$`)
	window = regexp.MustCompile(`^[0-9]+x[0-9]+$`)
)

// load validates the document's shape, then its meaning. blind is the frozen input, whose lines the quotes must be on.
func load(file, blind string) (*document, []string, error) {
	raw, err := os.ReadFile(file)
	if err != nil {
		return nil, nil, err
	}
	var any1 any
	if err := json.Unmarshal(raw, &any1); err != nil {
		return nil, nil, fmt.Errorf("%s: %w", file, err)
	}
	var schema map[string]any
	if err := readJSON(filepath.Join(blind, "flow.schema.json"), &schema); err != nil {
		return nil, nil, err
	}
	if bad := validate(schema, schema, any1, "flows.json"); len(bad) > 0 {
		return nil, bad, nil
	}
	var d document
	if err := json.Unmarshal(raw, &d); err != nil {
		return nil, nil, err
	}
	return &d, d.check(blind), nil
}

func (d *document) check(blind string) (bad []string) {
	fail := func(format string, a ...any) { bad = append(bad, fmt.Sprintf(format, a...)) }
	seen := map[string]bool{}
	once := func(kind, id string) {
		if seen[kind+id] {
			fail("%s %s is there twice", kind, id)
		}
		seen[kind+id] = true
	}
	for _, x := range d.Actors {
		once("actor ", x.ID)
	}
	for _, x := range d.Screens {
		once("screen ", x.ID)
	}
	at := map[string]string{}
	for _, x := range d.Targets {
		once("target ", x.ID)
		at[x.ID] = x.Screen
		if x.Screen != "any" && !seen["screen "+x.Screen] {
			fail("target %s is on the unknown screen %s", x.ID, x.Screen)
		}
		if regexp.MustCompile(`data-testid|\.tsx?\b|\[aria-|^\.|#\w+\[`).MatchString(x.Describe) {
			fail("target %s is described by code, not as the user sees it", x.ID)
		}
	}
	lines := map[string][]string{}
	cites := func(who string, list []cite) {
		for _, c := range list {
			if _, ok := lines[c.File]; !ok {
				b, err := os.ReadFile(filepath.Join(blind, filepath.FromSlash(c.File)))
				if err != nil || !strings.HasPrefix(c.File, "docs/") {
					fail("%s cites %s, which is not an input document", who, c.File)
					lines[c.File] = nil
					continue
				}
				lines[c.File] = strings.Split(string(b), "\n")
			}
			l := lines[c.File]
			if l == nil {
				continue
			}
			if c.Line < 1 || c.Line > len(l) || !strings.Contains(l[c.Line-1], c.Says) {
				fail("%s: %s:%d does not say %q", who, c.File, c.Line, c.Says)
			}
		}
	}
	for _, r := range d.Requirements {
		once("requirement ", r.ID)
		cites(r.ID, r.Provenance)
	}
	steps := func(who, screen string, list []step) string {
		for i, s := range list {
			where := fmt.Sprintf("%s step %d", who, i+1)
			field := func(word, needs string, has map[string]string) {
				for _, need := range strings.Fields(needs) {
					if has[need] == "" || has[need] == "0" {
						fail("%s: %s needs %s", where, word, need)
					}
				}
			}
			on := func(target string) {
				home, ok := at[target]
				if target == "" {
					return
				}
				if !ok {
					fail("%s: unknown target %s", where, target)
				} else if home != "any" && home != screen && screen != "" {
					fail("%s: %s is on the screen %s, and the user is on %s", where, target, home, screen)
				}
			}
			if needs, ok := can[s.Do.Action]; ok {
				field(s.Do.Action, needs, map[string]string{"target": s.Do.Target, "to": s.Do.To, "value": s.Do.Value})
				if s.Do.Action == "key" && !keys.MatchString(s.Do.Value) {
					fail("%s: unknown key %q", where, s.Do.Value)
				}
				if (s.Do.Action == "scroll" || s.Do.Action == "wait") && !whole.MatchString(s.Do.Value) {
					fail("%s: %s needs a whole number", where, s.Do.Action)
				}
			}
			on(s.Do.Target)
			on(s.Do.To)
			if s.Screen != "" {
				if !seen["screen "+s.Screen] {
					fail("%s leads to the unknown screen %s", where, s.Screen)
				}
				screen = s.Screen
			}
			for _, o := range s.See {
				if needs, ok := sees[o.Check]; ok {
					field(o.Check, needs, map[string]string{"target": o.Target, "value": o.Value, "for_s": strconv.Itoa(o.ForS)})
				}
				switch o.Check {
				case "absent", "stays_absent":
					if o.Target != "" && at[o.Target] == "" {
						fail("%s: unknown target %s", where, o.Target)
					}
				default:
					on(o.Target)
				}
				if o.Check == "state" && !slices.Contains(states, o.Value) {
					fail("%s: unknown state %q", where, o.Value)
				}
				if strings.HasPrefix(o.Check, "window_at") && !window.MatchString(o.Value) {
					fail("%s: %q is not a size", where, o.Value)
				}
				if (o.Check == "count_at_least" || strings.HasPrefix(o.Check, "clock_")) && !whole.MatchString(o.Value) {
					fail("%s: %s needs a whole number", where, o.Check)
				}
			}
		}
		return screen
	}
	// A block starts wherever its user is, so its first targets are not checked against a screen.
	blockEnd := map[string]string{}
	for _, b := range d.Blocks {
		once("block ", b.ID)
		blockEnd[b.ID] = steps("block "+b.ID, "", b.Steps)
	}
	covered := map[string]bool{}
	for _, f := range d.Flows {
		once("flow ", f.ID)
	}
	for _, f := range d.Flows {
		if !seen["actor "+f.Actor] {
			fail("%s: unknown actor %s", f.ID, f.Actor)
		}
		cites(f.ID, f.Provenance)
		for _, r := range f.Requirements {
			if !seen["requirement "+r] {
				fail("%s: unknown requirement %s", f.ID, r)
			}
			covered[r] = true
		}
		for _, r := range f.DependsOn {
			if !seen["flow "+r] || r == f.ID {
				fail("%s depends on the unknown flow %s", f.ID, r)
			}
		}
		if f.Status == "unresolved" {
			if f.Question == "" || len(f.Steps) > 0 {
				fail("%s is unresolved: it needs a question and no steps", f.ID)
			}
			continue
		}
		if !seen["screen "+f.Start.Screen] {
			fail("%s starts on the unknown screen %s", f.ID, f.Start.Screen)
		}
		screen := f.Start.Screen
		for _, b := range f.Setup {
			if !seen["block "+b] {
				fail("%s: unknown block %s", f.ID, b)
			} else if blockEnd[b] != "" {
				screen = blockEnd[b]
			}
		}
		steps(f.ID, screen, f.Steps)
		outcomes, pictures, acted := 0, 0, false
		for i, s := range f.Steps {
			acted = acted || (s.Do.Action != "none" && s.Do.Action != "remember" && s.Do.Action != "wait")
			for _, o := range s.See {
				if !o.Outcome {
					continue
				}
				if !acted && len(f.Setup) == 0 && o.Already == "" {
					fail("%s step %d: an outcome before any action needs `already`", f.ID, i+1)
				}
				outcomes++
				if o.Check == "picture" {
					pictures++
				}
			}
		}
		if outcomes == 0 || outcomes == pictures {
			fail("%s has no outcome that a program can check", f.ID)
		}
	}
	for _, r := range d.Requirements {
		if covered[r.ID] == (r.Uncovered != "") {
			fail("%s must be covered by a flow or say why in `uncovered`, and not both", r.ID)
		}
	}
	return bad
}

// all is the flow's steps after its setup blocks, and how many come from setup.
func (d *document) all(f flow) (list []step, setup int) {
	for _, id := range f.Setup {
		for _, b := range d.Blocks {
			if b.ID == id {
				list = append(list, b.Steps...)
			}
		}
	}
	return append(list, f.Steps...), len(list)
}

// missing names the words in the flow that the runner cannot do, in order and once each.
func (d *document) missing(f flow) (words []string) {
	add := func(kind, word, note string) {
		text := kind + " " + word
		if note != "" {
			text += " (" + note + ")"
		}
		if !slices.Contains(words, text) {
			words = append(words, text)
		}
	}
	steps, _ := d.all(f)
	for _, s := range steps {
		if _, ok := can[s.Do.Action]; !ok {
			add("action", s.Do.Action, s.Do.Value)
		}
		for _, o := range s.See {
			if _, ok := sees[o.Check]; !ok {
				add("observation", o.Check, o.Value)
			}
		}
	}
	return words
}

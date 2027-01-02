package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

const good = `{"schema":"uxflow/1","product":"P","actors":[{"id":"user","describe":"u"}],
"screens":[{"id":"home","name":"Home","source":"s"},{"id":"film","name":"Film","source":"s"}],
"targets":[{"id":"home.card","screen":"home","describe":"a film card"},{"id":"film.title","screen":"film","describe":"the title"}],
"requirements":[{"id":"REQ-A-1","text":"a card opens the film","provenance":[{"file":"docs/D.md","line":2,"says":"opens the film"}]}],
"blocks":[],"flows":[{"id":"UX-001","title":"t","actor":"user","status":"current","kind":"main","goal":"g",
"provenance":[{"file":"docs/D.md","line":2,"says":"opens the film"}],"requirements":["REQ-A-1"],"depends_on":[],"platforms":["windows"],
"start":{"screen":"home","state":"new"},"setup":[],
"steps":[{"do":{"action":"click","target":"home.card"},"screen":"film","see":[{"check":"text_is","target":"film.title","value":"X","outcome":true}]}]}]}`

func try(t *testing.T, text string) []string {
	t.Helper()
	dir := t.TempDir()
	schema, err := os.ReadFile(filepath.Join("..", "input", "flow.schema.json"))
	if err != nil {
		t.Fatal(err)
	}
	for name, body := range map[string]string{"flow.schema.json": string(schema), "docs/D.md": "# D\nA card opens the film.\n", "flows.json": text} {
		if err := write(filepath.Join(dir, name), body); err != nil {
			t.Fatal(err)
		}
	}
	_, bad, err := load(filepath.Join(dir, "flows.json"), dir)
	if err != nil {
		t.Fatal(err)
	}
	return bad
}

func TestCheck(t *testing.T) {
	if bad := try(t, good); len(bad) > 0 {
		t.Fatalf("the good document is refused: %v", bad)
	}
	for what, edit := range map[string][2]string{
		"is not a known field":             {`"goal":"g"`, `"goal":"g","extra":1`},
		"does not say":                     {`"line":2,"says":"opens the film"}],"requirements"`, `"line":1,"says":"opens the film"}],"requirements"`},
		"is on the screen film":            {`"screen":"film","see"`, `"see"`},
		"no outcome that a program":        {`,"outcome":true`, ``},
		"needs value":                      {`"value":"X",`, ``},
		"before any action":                {`{"action":"click","target":"home.card"}`, `{"action":"none"}`},
		"is not one of":                    {`"check":"text_is"`, `"check":"looks_nice"`},
		"must be covered by a flow or say": {`"requirements":["REQ-A-1"]`, `"requirements":["REQ-A-2"]`},
	} {
		text := strings.Replace(good, edit[0], edit[1], 1)
		if text == good {
			t.Fatalf("%s: the edit changed nothing", what)
		}
		if bad := strings.Join(try(t, text), "\n"); !strings.Contains(bad, what) {
			t.Errorf("want a refusal with %q, got %q", what, bad)
		}
	}
}

func TestMissingWordsHold(t *testing.T) {
	var d document
	if err := json.Unmarshal([]byte(strings.Replace(good, `"action":"click"`, `"action":"hover"`, 1)), &d); err != nil {
		t.Fatal(err)
	}
	if got := d.missing(d.Flows[0]); len(got) != 1 || got[0] != "action hover" {
		t.Fatalf("missing = %v", got)
	}
}

// What the engine checks share: a marked scratch folder and a sidecar on it, through the private stream-dev entry.
package engine

import (
	"context"
	"encoding/json"
	"errors"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/bogusyogi/rightkit/qa/go/installed"
)

// newScratch is a folder the private entry takes: of this name, in the temporary folder, holding the marker. It is kept
// when the test fails.
func newScratch(t *testing.T) string {
	t.Helper()
	scratch, err := os.MkdirTemp("", "stream-qa-engine-")
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(scratch, ".stream-qa-engine"), "")
	t.Cleanup(func() {
		if t.Failed() {
			t.Logf("scratch folder kept: %s", scratch)
			return
		}
		if err := os.RemoveAll(scratch); err != nil {
			t.Error(err)
		}
	})
	return scratch
}

func writeFile(t *testing.T, path, content string) {
	t.Helper()
	if err := os.MkdirAll(filepath.Dir(path), 0o700); err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatal(err)
	}
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	raw, err := os.ReadFile(path)
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

func exists(t *testing.T, path string) bool {
	t.Helper()
	_, err := os.Stat(path)
	if err != nil && !errors.Is(err, os.ErrNotExist) {
		t.Fatal(err)
	}
	return err == nil
}

type sidecar struct {
	t      *testing.T
	engine *installed.Engine
}

// startSidecar starts the engine on scratch and stops it, proven clean, when the test ends.
func startSidecar(t *testing.T, exe, scratch string) sidecar {
	t.Helper()
	engine, err := installed.StartTestEngine(t, installed.EngineOptions{Program: exe, Args: []string{"--qa-engine", scratch}})
	if err != nil {
		t.Fatalf("start the sidecar: %v", err)
	}
	t.Cleanup(func() {
		record, err := engine.Stop(installed.StopOptions{Reason: "check finished", NoBrowser: true})
		if err != nil || !record.Clean() {
			t.Errorf("the sidecar did not stop cleanly: %v", err)
		}
	})
	return sidecar{t: t, engine: engine}
}

func (s sidecar) send(method string, params map[string]any) (json.RawMessage, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()
	return s.engine.Call(ctx, method, params)
}

// call is a command that must succeed.
func (s sidecar) call(method string, params map[string]any) map[string]any {
	s.t.Helper()
	raw, err := s.send(method, params)
	if err != nil {
		s.t.Fatalf("sidecar %s: %v", method, err)
	}
	var reply map[string]any
	if err = json.Unmarshal(raw, &reply); err != nil {
		s.t.Fatalf("sidecar %s: %v", method, err)
	}
	return reply
}

// refused is a command the engine must refuse with code.
func (s sidecar) refused(code, method string, params map[string]any) *installed.WireError {
	s.t.Helper()
	_, err := s.send(method, params)
	var wire *installed.WireError
	if !errors.As(err, &wire) {
		s.t.Fatalf("sidecar %s %v: not refused: %v", method, params, err)
	}
	if wire.Code != code {
		s.t.Fatalf("sidecar %s: refused with %s, want %s", method, wire.Code, code)
	}
	return wire
}

// objects is the array of objects under key. A reply without that array fails, so an empty list is a real one.
func objects(t *testing.T, reply map[string]any, key string) []map[string]any {
	t.Helper()
	raw, ok := reply[key].([]any)
	if !ok {
		t.Fatalf("no %s array in %v", key, reply)
	}
	out := make([]map[string]any, 0, len(raw))
	for _, item := range raw {
		object, ok := item.(map[string]any)
		if !ok {
			t.Fatalf("%s holds something other than an object: %v", key, item)
		}
		out = append(out, object)
	}
	return out
}

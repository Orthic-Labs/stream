package repo

import (
	"os"
	"path/filepath"
	"testing"

	"github.com/Orthic-Labs/stream/qa/internal/streamapp"
)

func TestPrivateExecutable(t *testing.T) {
	dir := t.TempDir()
	for _, tc := range []struct {
		name, contents string
		accepted       bool
	}{
		{"stream", "RIGHTKIT-PRIVATE-DEV-ENTRY-PRESENT", false},
		{"stream-dev", "production", false},
		{"stream-dev", "RIGHTKIT-PRIVATE-DEV-ENTRY-PRESENT", true},
	} {
		path := filepath.Join(dir, tc.name)
		if err := os.WriteFile(path, []byte(tc.contents), 0o700); err != nil {
			t.Fatal(err)
		}
		if got := streamapp.PrivateExecutable(path) == nil; got != tc.accepted {
			t.Errorf("%s accepted=%v want %v", tc.name, got, tc.accepted)
		}
	}
}

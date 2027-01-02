package repo

import (
	"path/filepath"
	"testing"

	"github.com/bogusyogi/rightkit/qa/go/journeys"
)

func TestManifest(t *testing.T) {
	root, err := filepath.Abs("../../..")
	if err != nil {
		t.Fatal(err)
	}
	journeys.RequireFolders(t, root, "qa/go", map[string]string{"internal": "shared setup of the journey programs", "repo": "checks of the repository's own files, run by the Gate"})
}

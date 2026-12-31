// Package streamapp is what Stream's journey programs share: the programs their environment names and where the app
// keeps its data.
package streamapp

import (
	"bytes"
	"fmt"
	"os"
	"path/filepath"

	"github.com/bogusyogi/rightkit/qa/go/daemon"
)

// Arm is the switch that lets journeys run. Without it every journey is skipped as blocked.
const Arm = "STREAM_QA"

// marker is what rightkit-qa-host links into a private dev entry. The shipped program does not hold it.
const marker = "RIGHTKIT-PRIVATE-DEV-ENTRY-PRESENT"

// File is the absolute existing file the environment variable name gives.
func File(name string) (string, error) {
	path := os.Getenv(name)
	info, err := os.Stat(path)
	if !filepath.IsAbs(path) || err != nil || !info.Mode().IsRegular() {
		return "", fmt.Errorf("BLOCKED: %s must name an absolute existing executable", name)
	}
	return path, nil
}

// Folder is the absolute existing folder the environment variable name gives.
func Folder(name string) (string, error) {
	path := os.Getenv(name)
	info, err := os.Stat(path)
	if !filepath.IsAbs(path) || err != nil || !info.IsDir() {
		return "", fmt.Errorf("BLOCKED: %s must name an absolute existing folder", name)
	}
	return path, nil
}

// PrivateExecutable refuses anything but the private stream-dev program, the installed app above all.
func PrivateExecutable(path string) error {
	expected := "stream-dev"
	if filepath.Ext(path) == ".exe" {
		expected += ".exe"
	}
	link, err := os.Lstat(path)
	if err != nil || !link.Mode().IsRegular() || filepath.Base(path) != expected {
		return fmt.Errorf("STREAM_DEV must be the private stream-dev executable")
	}
	binary, err := os.ReadFile(path)
	if err != nil || !bytes.Contains(binary, []byte(marker)) {
		return fmt.Errorf("STREAM_DEV has no private entry marker")
	}
	return nil
}

// DevEntry is the private program STREAM_DEV names.
func DevEntry() (string, error) {
	path, err := File("STREAM_DEV")
	if err != nil {
		return "", err
	}
	return path, PrivateExecutable(path)
}

// DataFolder is the data folder of the test profile, `<per-user base>/Orthic Labs/stream-test/data` (orthic OD-54). The
// installed app's folder is never read. A journey only reads it.
func DataFolder() (string, error) {
	suite, err := daemon.PerUserDefault()
	if err != nil {
		return "", err
	}
	return filepath.Join(filepath.Dir(suite.Root()), "stream-test", "data"), nil
}

// OwnerDocuments are the installed app's own documents. A session compares them before and after; it never opens them.
func OwnerDocuments() ([]string, error) {
	suite, err := daemon.PerUserDefault()
	if err != nil {
		return nil, err
	}
	data := filepath.Join(filepath.Dir(suite.Root()), "stream", "data")
	var documents []string
	for _, name := range []string{"settings.json", "legal-receipt.json", "library.db"} {
		documents = append(documents, filepath.Join(data, name))
	}
	return documents, nil
}

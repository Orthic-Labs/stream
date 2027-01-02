package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
)

type sources struct {
	Files []struct {
		From         string   `json:"from"`
		Rank         int      `json:"rank"`
		Note         string   `json:"note"`
		DropSections []string `json:"drop_sections"`
	} `json:"files"`
	DropLines string `json:"drop_lines"`
}

type frozen struct {
	Path    string `json:"path"`
	Rank    int    `json:"rank"`
	Note    string `json:"note,omitempty"`
	Date    string `json:"last_changed,omitempty"`
	Dropped int    `json:"lines_dropped"`
	SHA256  string `json:"sha256"`
}

// freeze copies only the allowed documents of one revision, then the hand-written input, and hashes the whole.
func freeze(repo, rev, input, out string) error {
	var s sources
	if err := readJSON(filepath.Join(input, "sources.json"), &s); err != nil {
		return err
	}
	if entries, err := os.ReadDir(out); err == nil && len(entries) > 0 {
		return fmt.Errorf("%s is not empty", out)
	}
	drop, err := regexp.Compile(s.DropLines)
	if err != nil {
		return err
	}
	git := func(args ...string) (string, error) {
		b, err := exec.Command("git", append([]string{"-C", repo}, args...)...).Output()
		return string(b), err
	}
	full, err := git("rev-parse", rev+"^{commit}")
	if err != nil {
		return err
	}
	full = strings.TrimSpace(full)
	var files []frozen
	put := func(name string, text string, f frozen) error {
		f.Path, f.SHA256 = name, sum([]byte(text))
		files = append(files, f)
		return write(filepath.Join(out, filepath.FromSlash(name)), text)
	}
	for _, f := range s.Files {
		text, err := git("show", full+":"+f.From)
		if err != nil {
			return fmt.Errorf("%s: %w", f.From, err)
		}
		date, _ := git("log", "-1", "--format=%as", full, "--", f.From)
		text = strings.ReplaceAll(text, "\r\n", "\n")
		kept, n := cut(text, f.DropSections, drop)
		if err := put("docs/"+filepath.Base(f.From), kept, frozen{Rank: f.Rank, Note: f.Note, Date: strings.TrimSpace(date), Dropped: n}); err != nil {
			return err
		}
	}
	for _, name := range []string{"OWNER-DECISIONS.md", "FORMAT.md", "FIXTURES.md", "flow.schema.json"} {
		b, err := os.ReadFile(filepath.Join(input, name))
		if err != nil {
			return err
		}
		rank := 0
		if name == "OWNER-DECISIONS.md" {
			name, rank = "docs/OWNER-DECISIONS.md", 1
		}
		if err := put(name, strings.ReplaceAll(string(b), "\r\n", "\n"), frozen{Rank: rank}); err != nil {
			return err
		}
	}
	slices.SortFunc(files, func(a, b frozen) int { return strings.Compare(a.Path, b.Path) })
	var all strings.Builder
	for _, f := range files {
		fmt.Fprintf(&all, "%s  %s\n", f.SHA256, f.Path)
	}
	return json.NewEncoder(os.Stdout).Encode(map[string]any{"revision": full, "snapshot_sha256": sum([]byte(all.String())), "files": files})
}

// cut removes the named sections and every line drop matches.
func cut(text string, sections []string, drop *regexp.Regexp) (string, int) {
	var kept []string
	n, inside := 0, 0
	lines := strings.Split(text, "\n")
	for _, line := range lines {
		if level := len(line) - len(strings.TrimLeft(line, "#")); level > 0 && strings.HasPrefix(line[level:], " ") {
			if inside > 0 && level <= inside {
				inside = 0
			}
			if inside == 0 && slices.Contains(sections, strings.TrimSpace(line[level:])) {
				inside = level
			}
		}
		if inside > 0 || drop.MatchString(line) {
			n++
			continue
		}
		kept = append(kept, line)
	}
	return strings.Join(kept, "\n"), n
}

func sum(b []byte) string { h := sha256.Sum256(b); return hex.EncodeToString(h[:]) }

func write(path, text string) error {
	if err := os.MkdirAll(filepath.Dir(path), 0o755); err != nil {
		return err
	}
	return os.WriteFile(path, []byte(text), 0o644)
}

func readJSON(path string, into any) error {
	b, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	if err := json.Unmarshal(b, into); err != nil {
		return fmt.Errorf("%s: %w", path, err)
	}
	return nil
}

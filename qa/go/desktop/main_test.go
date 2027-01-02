// Stream's desktop journeys: the private stream-dev entry, hidden, on its own test profile (orthic OD-54). It starts
// each session as a first run and never opens the installed app's data or keys. Each journey is its own batch. See
// journeys.toml.
package desktop

import (
	"flag"
	"fmt"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/Orthic-Labs/stream/qa/internal/streamapp"
	"github.com/bogusyogi/rightkit/qa/go/journeys"
	"github.com/bogusyogi/rightkit/qa/go/rightctl"
)

var suite *rightctl.Suite

func TestMain(m *testing.M) {
	flag.Parse()
	journeys.RefuseTimeout(streamapp.Arm)
	if !journeys.Armed(streamapp.Arm) {
		os.Exit(m.Run())
	}
	exe, err := streamapp.DevEntry()
	refuse(err)
	ctl, err := streamapp.File("RIGHTCTL")
	refuse(err)
	evidence, err := streamapp.Folder("STREAM_QA_EVIDENCE")
	refuse(err)
	owner, err := streamapp.OwnerDocuments()
	refuse(err)
	// The private suite folder is the session's scratch root: the runner proves the owner's documents unchanged over it.
	temp, err := os.MkdirTemp("", "stream-qa-suite-")
	refuse(err)
	root, err := filepath.EvalSymlinks(temp)
	refuse(err)
	suite = rightctl.NewSuite(rightctl.Config{
		App: "stream", RightCtl: ctl, AppExe: exe, EvidenceRoot: evidence, Window: "main", SuiteRoot: root,
		Isolation: &rightctl.Isolation{OwnerRoots: owner, ScratchRoots: []string{root}},
	})
	code := suite.Run(m)
	if code == 0 {
		refuse(os.RemoveAll(root))
	}
	os.Exit(code)
}

func refuse(err error) {
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
}

const (
	setup       = `[data-testid="onboarding"]`
	noticeStep  = `[data-testid="onboarding"][data-step-id="notice"]`
	noticeLinks = noticeStep + ` .rk-onboarding__notices button`
	// acceptStep is any form of accept step: the agreement gate, its parts, or something to tick on the notice step.
	acceptStep  = `[data-testid="onboarding-legal"], .rk-legal-gate__agree, .rk-legal-gate__checkbox-row, [data-testid="onboarding"][data-step-id="notice"] input`
	setupFinish = `[data-testid="onboarding"] footer button:last-child`
	home        = `[data-testid="home"]`
	homePoster  = home + ` .pr-section [data-testid="poster"]`
)

// open is the journey's session. At its end the app is started again and taken back to Home, which is the baseline; the
// next session empties the test profile.
func open(t *testing.T, id string) *rightctl.Session {
	t.Helper()
	journeys.Gate(t, streamapp.Arm, "the private tester was not asked for")
	s, _ := suite.Session(t, id)
	s.RequireHealth()
	t.Cleanup(func() {
		failed := t.Failed()
		s.Restart()
		s.RequireHealth()
		mainView(t, s)
		if failed {
			s.RecoveryVerified()
		} else {
			s.BaselineVerified()
		}
	})
	return s
}

// started waits until the app shows its first-run screen or Home.
func started(s *rightctl.Session) {
	s.Until("the first-run screen or Home appears", 30*time.Second, func() bool {
		return s.Count(setup) > 0 || s.Count(acceptStep) > 0 || s.Count(home) > 0
	})
}

// checkNoticeStep is the first-run screen: a link for the licence and for each notice, and nothing to accept.
func checkNoticeStep(t *testing.T, s *rightctl.Session) {
	t.Helper()
	s.Until("the notice step appears", 30*time.Second, func() bool {
		return s.Count(noticeStep) > 0 || s.Count(acceptStep) > 0
	})
	s.None(acceptStep, "an accept step is on the screen")
	links := s.Trimmed(noticeLinks)
	for _, title := range []string{"Apache License 2.0", "Stream Privacy Notice", "Stream Third-Party Notices"} {
		if !slices.Contains(links, title) {
			t.Fatalf("the first run has no %q link; links: %q", title, links)
		}
	}
}

// mainView takes the app to Home, through the first-run notices when they are shown. Nothing is accepted on the way.
func mainView(t *testing.T, s *rightctl.Session) {
	t.Helper()
	started(s)
	s.None(acceptStep, "an accept step is on the screen")
	if s.Count(setup) > 0 {
		checkNoticeStep(t, s)
		s.Click(setupFinish)
	}
	s.See(home)
	s.None(acceptStep, "an accept step is on the screen")
}

// restart starts the app again on the session's data and returns at Home.
func restart(t *testing.T, s *rightctl.Session) {
	t.Helper()
	s.Restart()
	s.RequireHealth()
	mainView(t, s)
}

// dataFile is a path in the app's data folder.
func dataFile(t *testing.T, parts ...string) string {
	t.Helper()
	data, err := streamapp.DataFolder()
	if err != nil {
		t.Fatal(err)
	}
	return filepath.Join(append([]string{data}, parts...)...)
}

// text is everything the matches of selector show, joined.
func text(s *rightctl.Session, selector string) string {
	return strings.Join(s.Texts(selector), " ")
}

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

func TestManifest(t *testing.T) {
	root, err := filepath.Abs("../../..")
	if err != nil {
		t.Fatal(err)
	}
	journeys.RequireFolders(t, root, "qa/go", map[string]string{"internal": "shared setup of the journey programs", "repo": "checks of the repository's own files, run by the Gate"})
}

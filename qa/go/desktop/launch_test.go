package desktop

import (
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"time"

	"github.com/Orthic-Labs/stream/qa/internal/streamapp"
	"github.com/bogusyogi/rightkit/qa/go/journeys"
)

// Home with blank posters is a picture of flat colour, about 240 KB; poster art makes it many times larger.
const homeWithArtBytes = 1_000_000

// J-002: the app launches hidden, passes the first-run notices when they are shown, and Home shows the Cinemeta rows its
// engine fetched, with their art.
func TestLaunch(t *testing.T) {
	s := open(t, "J-002")
	s.Until("#root has rendered text", 30*time.Second, func() bool { return strings.TrimSpace(text(s, "#root")) != "" })
	mainView(t, s)
	s.Until("a Cinemeta shelf with posters", 30*time.Second, func() bool {
		return s.Count(homePoster) > 0 && strings.Contains(text(s, home), "Cinemeta")
	})
	picture := filepath.Join(s.Evidence(), "home.png")
	s.Until("Home is drawn with poster art", 30*time.Second, func() bool {
		s.Screenshot("home")
		info, err := os.Stat(picture)
		return err == nil && info.Size() > homeWithArtBytes
	})
}

// read is a file of the app's data folder, "" when the app has not written it.
func read(t *testing.T, parts ...string) string {
	t.Helper()
	raw, err := os.ReadFile(dataFile(t, parts...))
	if errors.Is(err, fs.ErrNotExist) {
		return ""
	}
	if err != nil {
		t.Fatal(err)
	}
	return string(raw)
}

// J-003: a first run links the licence and the notices, asks nothing to be accepted, keeps the setup progress in the
// settings document and is not shown again. Every session starts on an emptied test profile, so it is a new install.
func TestFirstRun(t *testing.T) {
	s := open(t, "J-003")
	started(s)
	if s.Count(setup) == 0 && s.Count(acceptStep) == 0 {
		t.Fatal("an emptied test profile did not show the first run")
	}
	checkNoticeStep(t, s)
	mainView(t, s)
	receipt := read(t, "legal-receipt.json")
	if strings.Contains(receipt, "individual") || strings.Contains(receipt, "enterprise") {
		t.Fatal("legal-receipt.json records an acceptance nobody was asked for")
	}
	settings := read(t, "settings.json")
	if !strings.Contains(settings, "onboarding.state") || !strings.Contains(settings, `"notice"`) {
		t.Fatal("settings.json does not hold the onboarding progress")
	}
	s.Restart()
	s.RequireHealth()
	s.See(home)
	s.None(acceptStep, "an accept step is shown after the restart")
	s.None(setup, "the first-run notices are shown again on relaunch")
}

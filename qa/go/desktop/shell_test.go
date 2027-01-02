package desktop

// The title bar, the service pages it opens and the settings. A service page is a second view in the window: the door
// reads and presses the app's own page only, so what a service shows or plays is not observed here.

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"math"
	"os"
	"runtime"
	"strings"
	"testing"
	"time"

	"github.com/bogusyogi/rightkit/qa/go/rightctl"
)

const (
	serviceArea    = `[data-testid="service-area"]`
	serviceFailure = serviceArea + ` [role="alert"]`
	loading        = `.pr-bar-progress`
	miniButton     = `[data-testid="mini"]`
	providers      = `[data-testid="providers"]`
	settingsButton = `[aria-label^="Settings"]`
)

type service struct{ id, name string }

var (
	youtube      = service{"youtube", "YouTube"}
	youtubeMusic = service{"youtube-music", "YouTube Music"}
	soundcloud   = service{"soundcloud", "SoundCloud"}
	netflix      = service{"netflix", "Netflix"}
	prime        = service{"prime", "Prime Video"}
	hotstar      = service{"hotstar", "JioHotstar"}
	appletv      = service{"appletv", "Apple TV"}
)

func (v service) button() string { return fmt.Sprintf(`[data-testid="provider-%s"]`, v.id) }

// opened waits until the shell has finished loading v's page, or says what it shows instead.
func opened(s *rightctl.Session, v service) error {
	open := fmt.Sprintf(`[aria-label="Open %s in your browser"]`, v.name)
	failure := ""
	err := rightctl.Within(v.name+" opens", time.Minute, func() bool {
		if s.Count(serviceFailure) > 0 {
			failure = strings.Join(s.Trimmed(serviceArea), " ")
			return true
		}
		return s.Count(open) == 1 && s.Count(loading) == 0
	})
	if err != nil {
		return err
	}
	if failure != "" {
		return errors.New(failure)
	}
	return nil
}

// J-004: every service in the registry opens from its title bar button, each in a fresh process.
func TestServices(t *testing.T) {
	s := open(t, "J-004")
	var failed []string
	for i, v := range []service{youtube, youtubeMusic, soundcloud, netflix, prime, hotstar, appletv} {
		if i == 0 {
			mainView(t, s)
		} else {
			restart(t, s)
		}
		s.Click(v.button())
		if err := opened(s, v); err != nil {
			s.Screenshot(v.id)
			failed = append(failed, v.id+": "+err.Error())
		}
	}
	if len(failed) > 0 {
		t.Fatal(strings.Join(failed, "; "))
	}
	// The Google services and SoundCloud share the profile that began as YouTube's; another name would sign everyone out.
	// Only Windows keeps a profile in a folder of the app's data.
	if runtime.GOOS == "windows" {
		for name, want := range map[string]bool{"youtube": true, "prime": true, "youtube-music": false, "soundcloud": false} {
			_, err := os.Stat(dataFile(t, "profiles", name))
			if err != nil && !errors.Is(err, fs.ErrNotExist) {
				t.Fatal(err)
			}
			if got := err == nil; got != want {
				t.Errorf("profile folder %s exists=%v, want %v", name, got, want)
			}
		}
	}
}

// J-005: with a service open, the title bar buttons switch to the next one again and again, the window keeps answering,
// and mini mode can still be turned on over the page.
func TestSwitching(t *testing.T) {
	s := open(t, "J-005")
	mainView(t, s)
	s.Click(youtube.button())
	for i, v := range []service{youtubeMusic, soundcloud, youtube, prime, youtube, prime, soundcloud} {
		s.Click(v.button())
		if err := opened(s, v); err != nil {
			t.Fatalf("switch %d to %s: %v", i+1, v.name, err)
		}
	}
	s.Click(miniButton)
	s.Until("mini mode is on", 30*time.Second, func() bool { return s.One(miniButton).Attr("aria-pressed") == "true" })
}

const (
	netflixButton = `[data-testid="provider-netflix"]`
	showNetflix   = `[data-testid="show-netflix"]`
	navPolicyLog  = `[data-testid="nav-policy-log"]`
	stored        = `[data-testid="app-settings"] [role="status"]`
	updateCheck   = `[data-setting-id="updates.status"] button`
	updateAnswer  = `:is([data-update-status="up_to_date"], [data-update-status="available"])`
)

// J-008: a platform turned off in Settings leaves the title bar at once, stays off after a restart and comes back. Every
// section of the shared settings panel can be seen, and Settings says what the release server answers when asked.
func TestPlatforms(t *testing.T) {
	s := open(t, "J-008")
	mainView(t, s)
	// An earlier build's legal receipt, under the app's former name; J-008's restart below opens it.
	writeData(t, `{"schemaVersion":1,"namespace":"playright-legal","values":{"version":"playright-2026-10-24-v1"},"revision":2}`,
		"legal-receipt.json")
	s.See(netflixButton)
	s.Click(settingsButton)
	s.One(navPolicyLog)
	s.None(navPolicyLog+":checked", "the per-run log policy starts turned on")
	s.Click(showNetflix)
	s.Gone(netflixButton)
	// The button goes at once; the message says the choice is stored, so a restart may follow.
	s.See(stored)
	// Per-run log mode holds for this run only and is strict again after a restart.
	s.Click(navPolicyLog)
	s.See(stored)

	// The choice is kept by a build that finds it under the app's former name.
	setNamespace(t, "settings.json", "playright")
	restart(t, s)
	s.Gone(netflixButton)
	for file, want := range map[string]string{"settings.json": "stream", "legal-receipt.json": "stream-legal"} {
		if got := namespace(t, file); got != want {
			t.Fatalf("%s is still under namespace %q, not %q", file, got, want)
		}
	}
	s.Click(settingsButton)
	s.One(navPolicyLog)
	s.None(navPolicyLog+":checked", "the per-run log policy stayed on over a restart")
	s.Click(showNetflix)
	s.See(netflixButton)
	for _, section := range []string{"legal", "about", "updates"} {
		s.Click(fmt.Sprintf(`.rk-settings__nav [data-section-id="%s"]`, section))
		s.Until("the "+section+" section has a height", 30*time.Second, func() bool {
			return s.One(".rk-settings__body").Box.Height >= 80
		})
	}
	s.Click(updateCheck)
	s.Until("the update check gets an answer", 30*time.Second, func() bool { return s.Count(updateAnswer) > 0 })
}

type size struct{ width, height float64 }

// viewport is the app page's size in CSS pixels: the shell is exactly as large as the window's page.
func viewport(s *rightctl.Session) size {
	box := s.One(".rk-shell").Box
	return size{box.Width, box.Height}
}

// near allows for rounding between physical and CSS pixels on a scaled screen.
func near(a, b size) bool { return math.Abs(a.width-b.width) <= 2 && math.Abs(a.height-b.height) <= 2 }

// miniSize is the size mini mode takes: 480x270, or what this data remembers of the last small window, held to the
// limits of src-tauri/src/mini.rs.
func miniSize(t *testing.T) size {
	t.Helper()
	first := size{480, 270}
	var place struct{ Width, Height float64 }
	if json.Unmarshal([]byte(read(t, "shell", "mini.json")), &place) != nil {
		return first
	}
	return size{min(max(place.Width, 320), 960), min(max(place.Height, 180), 560)}
}

// place is how mini mode remembers the small window it left (shell/mini.json).
type place struct {
	Width, Height float64
	Right, Bottom bool
}

// remembered waits until the app has written that the small window was left as want.
func remembered(t *testing.T, s *rightctl.Session, want place) {
	t.Helper()
	s.Until(fmt.Sprintf("the small window is remembered as %+v", want), 30*time.Second, func() bool {
		var got place
		if json.Unmarshal([]byte(read(t, "shell", "mini.json")), &got) != nil {
			return false
		}
		return got.Right == want.Right && got.Bottom == want.Bottom &&
			near(size{got.Width, got.Height}, size{want.Width, want.Height})
	})
}

// J-011: the mini button over a service page makes the window small, and a restart brings the normal window back.
// The title bar stays away for as long as the window is small. Not observed, since rightctl has no hover and reads only
// the app's own page: the small button over a service page (mini_bar.js) and leaving with it, dragging, staying on top,
// the corner the window takes, and the video filling it and seeking (mini_fill.js). J-007 presses the button that stands
// in for the title bar on the app's own pages.
func TestMiniMode(t *testing.T) {
	s := open(t, "J-011")
	mainView(t, s)
	// A remembered size outside the limits is held to them: too wide and too low here, the other two in J-007.
	writeData(t, `{"width":9000,"height":10,"right":true,"bottom":true}`, "shell", "mini.json")
	want := size{960, 180}
	s.Click(youtube.button())
	if err := opened(s, youtube); err != nil {
		t.Fatal(err)
	}
	s.Click(miniButton)
	s.Until(fmt.Sprintf("the window is %.0fx%.0f", want.width, want.height), 30*time.Second, func() bool {
		return near(viewport(s), want)
	})
	button := s.One(miniButton)
	if button.Attr("aria-pressed") != "true" || button.Attr("aria-label") != "Leave mini mode" {
		t.Fatal("the mini button does not say that mini mode is on")
	}
	if s.One(".rk-top").Visible {
		t.Fatal("the title bar shows in mini mode")
	}
	s.None(providers, "the provider buttons stay in mini mode")
	s.None(settingsButton, "the settings button stays in mini mode")
	s.Screenshot("mini")

	restart(t, s)
	s.Until("the normal window is back", 30*time.Second, func() bool {
		now := viewport(s)
		return now.width >= 960-2 && now.height >= 560-2
	})
	s.See(providers)
}

package desktop

// Stream's own Stremio pages and player. These journeys change add-ons and watched marks, which a signed-in Stremio
// account syncs away from this computer where no restore reaches, so they end as BLOCKED when one is signed in.
// Nothing is heard: mpv is outside the page's mute, so a clip with no audio track plays first, the volume goes to 0 in
// it, and the film loads into that same player.

import (
	"io/fs"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"github.com/Orthic-Labs/stream/qa/internal/streamapp"
	"github.com/bogusyogi/rightkit/qa/go/journeys"
	"github.com/bogusyogi/rightkit/qa/go/rightctl"
)

const (
	// The test add-on of qa/addon, at the commits the journeys were written against (then under qa-e2e/).
	filmAddon     = "https://raw.githubusercontent.com/Orthic-Labs/stream/2c459c9d90a8ba1f93e769b43271faa5640537ed/qa-e2e/addon/manifest.json"
	watchingAddon = "https://raw.githubusercontent.com/Orthic-Labs/stream/c2cc48655796a3a8df4bcbbc5c9c719be8ba072a/qa-e2e/addon/manifest.json"

	addonsTab  = `[data-testid="nav-addons"]`
	addonURL   = `[data-testid="addon-url"]`
	addonList  = `.pr-addon-list`
	stremio    = `[data-testid="provider-stremio"]`
	testFilm   = `[data-testid="home"] [data-meta-id="prtest-bbb"]`
	detail     = `[data-testid="detail"]`
	player     = `[data-testid="player"]`
	playerBack = `[data-testid="player-back"]`
	playPause  = `[data-testid="play-pause"]`
	volume     = player + ` input[aria-label="Volume"]`
	panel      = `.pr-panel`

	// Where three jumps of 30 seconds end, past the point where a title is worth resuming.
	sought = 90
	// A torrent finds its peers first.
	peers = 150 * time.Second
)

// The test add-on's sources, in the order it lists them.
const (
	silentSource  = 1
	directSource  = 2
	torrentSource = 3
	deadSource    = 4
)

func sourceRow(n int) string {
	return detail + ` .pr-stream-list li:nth-child(` + strconv.Itoa(n) + `) [data-testid="stream"]`
}

// signedOut blocks the journey unless Library says no Stremio account is signed in.
func signedOut(t *testing.T, s *rightctl.Session) {
	t.Helper()
	s.Click(`[data-testid="nav-library"]`)
	s.See(`[data-testid="library"]`)
	err := rightctl.Within("Library says it is signed out", 30*time.Second, func() bool {
		return strings.Contains(text(s, `[data-testid="library"]`), "Sign in to your Stremio account")
	})
	if err != nil {
		journeys.Block(t, streamapp.Arm,
			"a Stremio account is signed in, or its state cannot be read; this journey would change what syncs to it")
	}
}

// enter types an address into the add-on field a path segment at a time: sent in one burst on the Mac, the keys after
// about thirty characters land outside the field, where "/" opens Stream's search.
func enter(s *rightctl.Session, address string) {
	s.Click(addonsTab)
	s.Click(addonURL)
	for _, piece := range strings.SplitAfter(address, "/") {
		s.Write(piece)
	}
	s.Holds(addonURL, address)
}

func install(s *rightctl.Session, address string) {
	enter(s, address)
	s.Click(`[data-testid="addon-install"]`)
	s.Until("the add-on is listed", 30*time.Second, func() bool {
		return strings.Contains(text(s, addonList), "PlayRight QA")
	})
}

// seconds reads a clock such as "1:02:03".
func seconds(clock string) (int, bool) {
	total := 0
	for _, part := range strings.Split(strings.TrimSpace(clock), ":") {
		n, err := strconv.Atoi(part)
		if err != nil || n < 0 {
			return 0, false
		}
		total = total*60 + n
	}
	return total, true
}

// press shows the player's controls, which hide after 3 s of playback, and presses one. The player gives F9 no other
// meaning.
func press(s *rightctl.Session, selector string) {
	s.Key("f9")
	s.Click(selector)
}

// waitPast waits until the film's clock reads at least second, of a film at least length long ("0:12 / 9:56").
func waitPast(t *testing.T, s *rightctl.Session, second, length int, limit time.Duration) (at, of int) {
	t.Helper()
	s.Until("the film passes "+strconv.Itoa(second)+" s", limit, func() bool {
		s.Key("f9")
		if failed := strings.TrimSpace(text(s, `.pr-notice.rk-notice--bad`)); failed != "" {
			t.Fatalf("the player says: %s", failed)
		}
		now, end, ok := strings.Cut(text(s, `.pr-time`), "/")
		if !ok {
			return false
		}
		var readNow, readEnd bool
		at, readNow = seconds(now)
		of, readEnd = seconds(end)
		return readNow && readEnd && at >= second && of >= length
	})
	return at, of
}

func openFilm(s *rightctl.Session) {
	s.Click(stremio)
	s.Click(testFilm)
	s.See(detail)
	s.Click(`[data-testid="how-picked"]`)
	s.Click(`[data-testid="all-sources"]`)
	s.One(sourceRow(torrentSource))
}

// quiet brings the volume to 0 with the player's own Mute button: a sent Home key moves no slider in a Mac web view.
func quiet(s *rightctl.Session) {
	s.Appears(volume, 30*time.Second)
	if v, _ := s.Value(volume); v != "0" {
		press(s, player+` [aria-label="Mute"]`)
	}
	s.WaitValue(volume, "0", 30*time.Second)
}

// silence plays the silent clip and brings the volume to 0.
func silence(t *testing.T, s *rightctl.Session) {
	t.Helper()
	s.Click(sourceRow(silentSource))
	s.See(player)
	waitPast(t, s, 1, 5, 30*time.Second)
	quiet(s)
}

func label(s *rightctl.Session, selector, want string) {
	s.Until(selector+" says "+want, 30*time.Second, func() bool { return s.One(selector).Attr("aria-label") == want })
}

// J-007: a stream add-on installs, and its free film plays in Stream's own player: direct, then as a torrent after the
// consent prompt, then with a service page open behind it.
func TestStremio(t *testing.T) {
	s := open(t, "J-007")
	mainView(t, s)
	signedOut(t, s)
	install(s, filmAddon)

	openFilm(s)
	silence(t, s)

	openFilm(s)
	s.Click(sourceRow(directSource))
	s.See(player)
	_, length := waitPast(t, s, 3, 60, 30*time.Second)
	s.None(`.pr-video-note`, "the film plays in a separate window, not inside Stream")
	for _, past := range []int{30, 60, sought} {
		press(s, `[aria-label="Forward 30 seconds"]`)
		waitPast(t, s, past, 60, 30*time.Second)
	}
	at, _ := waitPast(t, s, sought, 60, 30*time.Second)
	press(s, playPause)
	label(s, playPause, "Play")
	press(s, playPause)
	label(s, playPause, "Pause")
	press(s, `[data-testid="open-subtitles"]`)
	s.One(panel)
	t.Logf("direct: played, sought to %d s of %d s, paused and resumed", at, length)
	press(s, `[data-testid="open-subtitles"]`)

	miniAndBack(t, s)

	openFilm(s)
	s.Click(sourceRow(torrentSource))
	s.Click(`[data-testid="p2p-allow"]`)
	// The same film goes on where the direct stream was paused.
	at, length = waitPast(t, s, sought, 60, peers)
	press(s, `[data-testid="open-quality"]`)
	if !strings.Contains(text(s, panel), "peer-to-peer") {
		t.Fatal("the player does not say the torrent is peer-to-peer")
	}
	press(s, playerBack)
	s.Until("the torrent's cache is deleted", 30*time.Second, func() bool { return cacheFiles(t) == 0 })
	t.Logf("torrent: asked first, resumed and played at %d s of %d s, cache deleted on stop", at, length)

	s.Click(stremio)
	s.One(`[data-testid="resume-primary"]`)

	s.Click(youtube.button())
	if err := opened(s, youtube); err != nil {
		t.Fatal(err)
	}
	openFilm(s)
	s.Click(sourceRow(silentSource))
	s.See(player)
	waitPast(t, s, 2, 0, 30*time.Second)
	if strings.Contains(text(s, "body"), "Playing in the player window") {
		t.Fatal("after a service the film plays in a separate window")
	}
}

// miniAndBack makes the window small from the player and brings it back, twice: at first into the bottom right corner,
// then from a remembered top left corner and a size outside the limits. Each time the corner and size are remembered.
func miniAndBack(t *testing.T, s *rightctl.Session) {
	t.Helper()
	first := miniSize(t)
	smallAndBack(t, s, first)
	remembered(t, s, place{first.width, first.height, true, true})
	// Too narrow and too tall; J-011 has the other two limits.
	writeData(t, `{"width":10,"height":9000,"right":false,"bottom":false}`, "shell", "mini.json")
	smallAndBack(t, s, size{320, 560})
	remembered(t, s, place{320, 560, false, false})
}

// smallAndBack: no title bar, and one small button in the top right corner of the picture, which brings the window back.
// Its showing on hover is not observed, since rightctl has no hover.
func smallAndBack(t *testing.T, s *rightctl.Session, small size) {
	t.Helper()
	const restore = `[data-testid="mini-restore"]`
	full := viewport(s)
	press(s, `[aria-label="Mini player, always on top"]`)
	s.Until("the window is small", 30*time.Second, func() bool { return near(viewport(s), small) })
	if s.One(".rk-top").Visible {
		t.Fatal("the title bar shows in the mini player")
	}
	box := s.One(restore).Box
	if box.Width > 40 || box.Height > 40 || box.X < small.width/2 || box.Y > small.height/2 {
		t.Fatalf("the restore button is not a small one in the top right corner: %+v", box)
	}
	s.Click(restore)
	s.Until("the window is back", 30*time.Second, func() bool { return near(viewport(s), full) })
	s.Gone(restore)
}

// cacheFiles counts the files of the torrent cache; a folder that is not there holds none.
func cacheFiles(t *testing.T) int {
	t.Helper()
	count := 0
	err := filepath.WalkDir(dataFile(t, "stream-cache"), func(_ string, entry fs.DirEntry, err error) error {
		// A folder that is absent, or a file deleted while the walk runs, is not counted.
		if err == nil && !entry.IsDir() {
			count++
		}
		return nil
	})
	if err != nil {
		t.Fatal(err)
	}
	return count
}

// J-009: Torrentio is set up on Stream's own screen: options are chosen, saved and shown again when it is reopened.
func TestTorrentio(t *testing.T) {
	const (
		screen = `[data-testid="torrentio"]`
		chosen = `[data-testid^="source-"][aria-pressed="true"]`
	)
	s := open(t, "J-009")
	mainView(t, s)
	signedOut(t, s)
	// A settings page is opened over HTTPS only, and never with a name in the address.
	for _, address := range []string{"http://a.example", "https://me@a.example"} {
		enter(s, address)
		s.Click(`[data-testid="addon-configure"]`)
		s.Until(address+" is refused", 30*time.Second, func() bool {
			return strings.Contains(text(s, `[data-testid="addon-config"]`), "starts with https://")
		})
		s.ClickText("Back to Add-ons")
	}
	enter(s, "torrentio.strem.fun")
	s.Click(`[data-testid="addon-configure"]`)
	s.See(screen)
	s.Click(screen + ` section:nth-of-type(2) .pr-actions button:last-child`)
	s.Click(`[data-testid="source-yts"]`)
	s.Click(`[data-testid="quality-4k"]`)
	s.Click(`[data-testid="torrentio-limit"]`)
	s.Write("5")
	s.Click(`[data-testid="torrentio-save"]`)
	s.Until("the settings are saved", 30*time.Second, func() bool { return strings.Contains(text(s, screen), "Saved.") })

	s.Click(addonsTab)
	s.See(addonList)
	s.Until("one Torrentio is in the list", 30*time.Second, func() bool {
		return strings.Count(text(s, addonList), "Torrentio") == 1
	})
	s.Click(addonList + ` [data-testid="addon-settings"]`)
	s.See(screen)
	if n := s.Count(chosen); n != 1 || s.Count(`[data-testid="source-yts"][aria-pressed="true"]`) != 1 {
		t.Fatalf("reopened with %d sources chosen, not the one that was saved", n)
	}
	if s.Count(`[data-testid="quality-4k"][aria-pressed="false"]`) != 1 {
		t.Fatal("4K was turned off, and is on after reopening")
	}
}

const (
	discover  = `[data-testid="discover"]`
	firstCard = discover + ` .pr-grid > .pr-poster[data-meta-id]:first-child`
	summary   = `.pr-summary`
	firstTick = detail + ` .pr-episode-list li:first-child .pr-tick`
	back      = detail + ` .pr-back`
)

// J-010: what the screens promise. Discover filters by genre and Back keeps its place; an episode marked watched stays
// marked; a source that answers 404 is replaced without a word from the person; leaving the player stops it.
func TestWatching(t *testing.T) {
	s := open(t, "J-010")
	mainView(t, s)
	signedOut(t, s)

	s.Click(`[data-testid="nav-discover"]`)
	s.One(firstCard)
	s.Click(`[aria-label="Genre"] button:nth-child(3)`)
	s.Until("the summary names the genre", 30*time.Second, func() bool { return strings.Contains(text(s, summary), " in ") })
	before := text(s, summary)
	s.Click(firstCard)
	s.See(detail)
	s.Click(back)
	s.See(discover)
	if after := text(s, summary); after != before {
		t.Fatalf("Back changed the list from %q to %q", before, after)
	}

	s.Click(`[data-testid="nav-discover"]`)
	s.Click(`[aria-label="Type"] button:nth-child(3)`)
	s.Until("a list of series", 30*time.Second, func() bool { return strings.Contains(text(s, summary), " series,") })
	s.Click(firstCard)
	ticked := func() bool { return s.One(firstTick).Attr("aria-pressed") == "true" }
	was := ticked()
	s.Click(firstTick)
	s.Until("the mark changes", 30*time.Second, func() bool { return ticked() != was })
	s.Click(back)
	s.One(firstCard)
	s.Click(firstCard)
	s.Until("the mark is remembered", 30*time.Second, func() bool { return ticked() != was })

	install(s, watchingAddon)
	source := func(n int) {
		s.Click(stremio)
		s.One(testFilm)
		// Home's rows arrive one by one and push each other down: a press sent meanwhile lands on a neighbour.
		s.Steady("Home", func() []string { return s.Texts(home) })
		s.Click(testFilm)
		s.Until("the film's own page", 30*time.Second, func() bool { return strings.Contains(text(s, detail), "Big Buck Bunny") })
		s.Click(`[data-testid="how-picked"]`)
		s.Click(`[data-testid="all-sources"]`)
		s.Click(sourceRow(n))
		s.See(player)
	}
	source(silentSource)
	waitPast(t, s, 2, 0, 30*time.Second)
	quiet(s)
	press(s, playerBack)
	s.See(detail)

	source(deadSource)
	// Another source takes over from the dead one.
	waitPast(t, s, 2, 0, 30*time.Second)
	press(s, playerBack)
	s.See(detail)
	s.None(player, "the player stayed after Back")
}

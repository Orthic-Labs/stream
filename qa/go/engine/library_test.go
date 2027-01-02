// The media library through the engine's sidecar, on scratch data. None of these commands uses the network.
package engine

import (
	"strconv"
	"testing"
	"time"
)

func librarySidecar(t *testing.T, exe string) sidecar {
	t.Helper()
	return startSidecar(t, exe, newScratch(t))
}

func historyIsStrippedHTTPSOnlyDeduplicatedNewestFirst(t *testing.T, exe string) {
	s := librarySidecar(t, exe)
	for _, url := range []string{"http://x.example/", "https://x.example/#frag", "https://:secret@x.example/"} {
		s.refused("invalid_input", "history.record", map[string]any{"serviceId": "a", "url": url})
	}
	one := map[string]any{"serviceId": "a", "url": "https://x.example/1", "title": "One"}
	s.call("history.record", one)
	s.call("history.record", map[string]any{"serviceId": "b", "url": "https://y.example/2"})
	s.call("history.record", one)
	items := objects(t, s.call("history.list", map[string]any{}), "items")
	if len(items) != 2 || items[0]["url"] != "https://x.example/1" || items[1]["url"] != "https://y.example/2" {
		t.Fatalf("history: %v", items)
	}
}

func watchlistRoundTripsAndKeepsOnlyHTTPSPosters(t *testing.T, exe string) {
	s := librarySidecar(t, exe)
	list := func() []map[string]any { return objects(t, s.call("watchlist.list", map[string]any{}), "items") }
	s.call("watchlist.add", map[string]any{"id": "tt1", "type": "movie", "name": "A", "poster": "javascript:x"})
	if items := list(); len(items) != 1 || items[0]["poster"] != nil {
		t.Fatalf("an unsafe poster was kept or the title was not added: %v", items)
	}
	s.call("watchlist.remove", map[string]any{"id": "tt1"})
	if items := list(); len(items) != 0 {
		t.Fatalf("the title was not removed: %v", items)
	}
	// Adding again without a poster keeps the one there was.
	const poster = "https://x.example/p.jpg"
	s.call("watchlist.add", map[string]any{"id": "tt1", "type": "movie", "name": "A", "poster": poster})
	s.call("watchlist.add", map[string]any{"id": "tt1", "type": "movie", "name": "A"})
	if items := list(); len(items) != 1 || items[0]["poster"] != poster {
		t.Fatalf("the poster was lost: %v", items)
	}
}

func resumeAt(t *testing.T, s sidecar, media, video string) any {
	t.Helper()
	params := map[string]any{"mediaId": media}
	if video != "" {
		params["videoId"] = video
	}
	reply := s.call("progress.resume", params)
	position, ok := reply["positionSec"]
	if !ok {
		t.Fatalf("progress.resume answered without positionSec: %v", reply)
	}
	return position
}

func progressResumesOnlyUnfinishedTitles(t *testing.T, exe string) {
	s := librarySidecar(t, exe)
	save := func(id string, position float64) {
		s.call("progress.save", map[string]any{"mediaId": id, "type": "movie", "name": id, "positionSec": position, "durationSec": 1000})
	}
	save("tt1", 500)
	save("tt2", 990)
	save("tt3", 5)
	if resumeAt(t, s, "tt1", "") != float64(500) || resumeAt(t, s, "tt2", "") != nil {
		t.Fatal("resume positions are wrong")
	}
	if items := objects(t, s.call("progress.list", map[string]any{}), "items"); len(items) != 1 || items[0]["mediaId"] != "tt1" {
		t.Fatalf("continue watching: %v", items)
	}
	s.refused("invalid_input", "progress.save", map[string]any{"mediaId": "x", "type": "movie", "name": "x", "positionSec": -1, "durationSec": 1})
}

func aFinishedLatestEpisodeKeepsTheTitleOffTheList(t *testing.T, exe string) {
	s := librarySidecar(t, exe)
	save := func(video string, position float64) {
		s.call("progress.save", map[string]any{"mediaId": "tt1", "videoId": video, "type": "series", "name": "A", "positionSec": position, "durationSec": 1000})
	}
	list := func() []map[string]any { return objects(t, s.call("progress.list", map[string]any{}), "items") }
	save("1:1", 500)
	if items := list(); len(items) != 1 {
		t.Fatalf("the unfinished episode is not listed: %v", items)
	}
	// "Newest" is by the millisecond of the save, so the second one must fall in a later millisecond.
	time.Sleep(50 * time.Millisecond)
	save("1:2", 990)
	if items := list(); len(items) != 0 {
		t.Fatalf("an earlier episode came back: %v", items)
	}
}

func watchedIsCountedOnceAndCanBeChanged(t *testing.T, exe string) {
	s := librarySidecar(t, exe)
	save := func(position float64) {
		s.call("progress.save", map[string]any{"mediaId": "tt1", "type": "series", "videoId": "tt1:1:1", "name": "A", "positionSec": position, "durationSec": 1000})
	}
	list := func(media string) []map[string]any {
		return objects(t, s.call("watched.list", map[string]any{"mediaId": media}), "items")
	}
	mark := func(videos []string, watched bool) map[string]any {
		return map[string]any{"mediaId": "tt1", "type": "series", "name": "A", "videoIds": videos, "watched": watched}
	}
	save(500)
	if len(list("tt1")) != 0 {
		t.Fatal("an unfinished episode counts as watched")
	}
	save(960)
	save(990)
	if items := list("tt1"); len(items) != 1 || items[0]["plays"] != float64(1) {
		t.Fatalf("reaching the end did not count once: %v", items)
	}
	save(100)
	save(970)
	if items := list("tt1"); len(items) != 1 || items[0]["plays"] != float64(2) {
		t.Fatalf("a second viewing did not count: %v", items)
	}
	s.call("watched.set", mark([]string{"tt1:1:1", "tt1:1:2"}, true))
	if items := list("tt1"); len(items) != 2 {
		t.Fatalf("marking watched: %v", items)
	}
	s.call("watched.set", mark([]string{"tt1:1:1"}, false))
	if items := list("tt1"); len(items) != 1 || items[0]["videoId"] != "tt1:1:2" {
		t.Fatalf("marking not watched: %v", items)
	}
	save(400)
	s.call("watched.set", mark([]string{"tt1:1:1"}, true))
	if resumeAt(t, s, "tt1", "tt1:1:1") != nil {
		t.Fatal("a watched episode still resumes")
	}
	// The engine takes at most 5000 videos in one call.
	many := make([]string, 5001)
	for i := range many {
		many[i] = strconv.Itoa(i)
	}
	s.refused("invalid_input", "watched.set", mark(many, true))
	if len(list("tt1")) != 2 || len(list("tt2")) != 0 {
		t.Fatal("a refused call or another title changed what was watched")
	}
}

func invalidVideoIDsLeaveWatchedAndProgressUnchanged(t *testing.T, exe string) {
	s := librarySidecar(t, exe)
	s.call("progress.save", map[string]any{"mediaId": "tt1", "type": "series", "name": "A", "positionSec": 300, "durationSec": 1000})
	s.call("progress.save", map[string]any{"mediaId": "tt1", "type": "series", "videoId": "tt1:1:1", "name": "A", "positionSec": 450, "durationSec": 1000})
	for i, bad := range []any{
		"tt1:1:1",
		42,
		map[string]any{"id": "tt1:1:1"},
		[]any{"tt1:1:1", 123},
		[]any{"tt1:1:1", nil},
		[]any{"tt1:1:1", ""},
	} {
		t.Logf("bad videoIds %d", i)
		s.refused("invalid_input", "watched.set", map[string]any{"mediaId": "tt1", "type": "series", "name": "A", "videoIds": bad, "watched": true})
	}
	if items := objects(t, s.call("watched.list", map[string]any{"mediaId": "tt1"}), "items"); len(items) != 0 {
		t.Fatalf("a refused call marked something watched: %v", items)
	}
	if resumeAt(t, s, "tt1", "") != float64(300) || resumeAt(t, s, "tt1", "tt1:1:1") != float64(450) {
		t.Fatal("a refused call removed a saved position")
	}
}

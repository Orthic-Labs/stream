// The Stremio side through the engine's sidecar. Some checks seed the scratch add-on collection and use no network; the
// others ask the pinned QA add-on of qa/addon and Cinemeta, as the desktop journeys do. No account is signed in.
package engine

import (
	"encoding/json"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// The test add-on of qa/addon at the commit the desktop journeys pin (then under qa-e2e/).
const qaAddon = "https://raw.githubusercontent.com/Orthic-Labs/stream/2c459c9d90a8ba1f93e769b43271faa5640537ed/qa-e2e/addon/manifest.json"

// seedAddons writes the installed add-on collection as the engine stores it, so that listing it fetches nothing.
func seedAddons(t *testing.T, scratch string, addons ...map[string]any) {
	t.Helper()
	raw, err := json.Marshal(addons)
	if err != nil {
		t.Fatal(err)
	}
	writeFile(t, filepath.Join(scratch, "data", "stremio", "installed_addons.json"), string(raw))
}

func seeded(url, name, description string) map[string]any {
	return map[string]any{
		"transportUrl": url,
		"flags":        map[string]any{"official": false, "protected": false},
		"manifest": map[string]any{
			"id": "qa.seeded", "version": "1.0.0", "name": name, "description": description,
			"types": []string{"movie"}, "resources": []string{"stream"}, "catalogs": []any{},
		},
	}
}

func addonTextsAreShownBoundedAndPlain(t *testing.T, exe string) {
	scratch := newScratch(t)
	seedAddons(t, scratch,
		seeded("https://a.example/manifest.json", "A\u202eB\n", strings.Repeat("d", 4000)),
		seeded("https://b.example/manifest.json", "\u200b \u200d\ufeff", "plain"),
		seeded("https://c.example/manifest.json", "a\u200db", "plain"),
	)
	addons := objects(t, startSidecar(t, exe, scratch).call("addons.list", map[string]any{}), "addons")
	if len(addons) != 3 {
		t.Fatalf("add-ons: %d", len(addons))
	}
	if addons[0]["name"] != "AB" || addons[0]["description"] != strings.Repeat("d", 1000) {
		t.Fatal("a direction character, a newline or an unbounded description is shown")
	}
	if addons[1]["name"] != "" || addons[2]["name"] != "a\u200db" {
		t.Fatalf("zero-width characters: %q, %q", addons[1]["name"], addons[2]["name"])
	}
}

func addonAddressesAreValidated(t *testing.T, exe string) {
	scratch := newScratch(t)
	const removed, kept = "https://example.org/x/manifest.json", "https://b.example/manifest.json"
	seedAddons(t, scratch, seeded(removed, "X", "x"), seeded(kept, "B", "b"))
	s := startSidecar(t, exe, scratch)
	for _, address := range []string{
		"http://example.org/manifest.json",
		"https://example.org/other.json",
		"https://u:p@example.org/manifest.json",
		"file:///etc/manifest.json",
	} {
		s.refused("invalid_addon_url", "addons.remove", map[string]any{"transportUrl": address})
	}
	// A stremio:// link is the same add-on over https.
	s.call("addons.remove", map[string]any{"transportUrl": "stremio://example.org/x/manifest.json"})
	addons := objects(t, s.call("addons.list", map[string]any{}), "addons")
	if len(addons) != 1 || addons[0]["transportUrl"] != kept {
		t.Fatalf("after removal: %v", addons)
	}
}

func aRefusedRequestDoesNotRepeatTheAddress(t *testing.T, exe string) {
	s := startSidecar(t, exe, newScratch(t))
	for _, refusal := range []struct{ code, address string }{
		{"invalid_addon_url", "http://a.example/secret-key/manifest.json"},
		{"addon_request_failed", "https://127.0.0.1/secret-key/manifest.json"},
	} {
		wire := s.refused(refusal.code, "addons.install", map[string]any{"transportUrl": refusal.address})
		if strings.Contains(wire.Message, "secret-key") || strings.Contains(string(wire.Details), "secret-key") {
			t.Fatalf("the refusal repeats the address: %s", wire.Message)
		}
	}
	if strings.Contains(s.engine.Stderr(), "secret-key") {
		t.Fatal("the engine's log repeats the address")
	}
}

// A record written before keys moved to the OS store holds the key. With no store, the sign-in lasts this run only and the
// record loses the key all the same.
func aStoredKeyWithNoKeyStoreLastsOneRunAndLeavesTheRecord(t *testing.T, exe string) {
	scratch := newScratch(t)
	record := filepath.Join(scratch, "data", "stremio", "account.json")
	writeFile(t, record, `{"auth_key":"secret-key","email":"a@example.org"}`)
	t.Run("first run", func(t *testing.T) {
		status := startSidecar(t, exe, scratch).call("account.status", map[string]any{})
		if status["signedIn"] != true || status["sessionOnly"] != true || status["email"] != "a@example.org" {
			t.Fatalf("status: %v", status)
		}
	})
	if strings.Contains(readFile(t, record), "secret-key") {
		t.Fatal("the record still holds the key")
	}
	t.Run("next run", func(t *testing.T) {
		if status := startSidecar(t, exe, scratch).call("account.status", map[string]any{}); status["signedIn"] != false {
			t.Fatalf("status: %v", status)
		}
	})
}

func listedStreamsHaveOpaqueIDsAndNoAddresses(t *testing.T, exe string) {
	s := startSidecar(t, exe, newScratch(t))
	s.call("addons.install", map[string]any{"transportUrl": qaAddon})
	list := func() []map[string]any {
		reply := s.call("streams.list", map[string]any{"type": "movie", "id": "prtest-bbb"})
		raw, err := json.Marshal(reply)
		if err != nil {
			t.Fatal(err)
		}
		if strings.Contains(string(raw), "://") {
			t.Fatalf("the list carries an address: %s", raw)
		}
		if failed := objects(t, reply, "errors"); len(failed) != 0 {
			t.Fatalf("the add-on failed: %v", failed)
		}
		return objects(t, reply, "streams")
	}
	first, second := list(), list()
	if len(first) != 3 || len(second) != 3 {
		t.Fatalf("streams: %d, then %d", len(first), len(second))
	}
	opaque := regexp.MustCompile(`^[0-9a-f]{32}$`)
	seen := map[string]bool{}
	for _, stream := range slices.Concat(first, second) {
		id, _ := stream["candidateId"].(string)
		if !opaque.MatchString(id) || seen[id] {
			t.Fatalf("candidate id %q is not opaque and new", id)
		}
		seen[id] = true
	}
	resolve := func(i int, kind string) map[string]any {
		if first[i]["kind"] != kind {
			t.Fatalf("stream %d is %v, want %s", i, first[i]["kind"], kind)
		}
		// The first list's ids still play after the second list.
		played := s.call("streams.resolve", map[string]any{"candidateId": first[i]["candidateId"]})
		if played["kind"] != kind {
			t.Fatalf("stream %d resolves to %v", i, played["kind"])
		}
		return played
	}
	if url, _ := resolve(1, "direct")["url"].(string); !strings.HasPrefix(url, "https://archive.org/") {
		t.Fatalf("direct stream: %q", url)
	}
	torrent := resolve(2, "torrent")
	trackers, _ := torrent["trackers"].([]any)
	want := []any{"udp://tracker.opentrackr.org:1337/announce", "udp://explodie.org:6969/announce"}
	if torrent["infoHash"] != "dd8255ecdc7ca55fb0bbf81323d87062db1f6d1c" || torrent["fileIdx"] != float64(1) || !slices.Equal(trackers, want) {
		t.Fatalf("torrent: %v", torrent)
	}
}

// Live Cinemeta answers, so only the shape is checked, never a value that may change.
func cinemetaTitlesEpisodesAndSearch(t *testing.T, exe string) {
	s := startSidecar(t, exe, newScratch(t))
	unique := func(what string, items []map[string]any, key func(map[string]any) string) {
		t.Helper()
		seen := map[string]bool{}
		for _, item := range items {
			k := key(item)
			if k == "" || seen[k] {
				t.Fatalf("%s: %q is empty or twice", what, k)
			}
			seen[k] = true
		}
	}
	id := func(item map[string]any) string { value, _ := item["id"].(string); return value }
	text := func(item map[string]any, key string) string { value, _ := item[key].(string); return value }

	search := s.call("search.unified", map[string]any{"query": "big buck bunny", "requestId": "7", "region": "in"})
	results := objects(t, search, "results")
	providers, ok := search["providers"].(map[string]any)
	if search["requestId"] != "7" || len(results) == 0 || !ok || len(providers) != 0 {
		t.Fatalf("search without a TMDB key: %d results, providers %v", len(results), search["providers"])
	}
	unique("search results", results, func(item map[string]any) string { return text(item, "type") + ":" + id(item) })

	film, ok := s.call("meta.get", map[string]any{"type": "movie", "id": "tt0111161"})["meta"].(map[string]any)
	if !ok {
		t.Fatal("no film meta")
	}
	for _, key := range []string{"name", "imdbRating", "runtime", "released"} {
		if text(film, key) == "" {
			t.Fatalf("the film has no %s", key)
		}
	}
	for _, key := range []string{"genres", "cast"} {
		if values, _ := film[key].([]any); len(values) == 0 {
			t.Fatalf("the film has no %s", key)
		}
	}
	if !regexp.MustCompile(`^[A-Za-z0-9_-]+$`).MatchString(text(film, "trailer")) {
		t.Fatalf("the film's trailer is not a YouTube id: %q", text(film, "trailer"))
	}

	series, ok := s.call("meta.get", map[string]any{"type": "series", "id": "tt0903747"})["meta"].(map[string]any)
	if !ok {
		t.Fatal("no series meta")
	}
	videos := objects(t, series, "videos")
	if !slices.ContainsFunc(videos, func(v map[string]any) bool { return text(v, "title") != "" && text(v, "overview") != "" }) {
		t.Fatalf("no episode of %d has a title and an overview", len(videos))
	}

	if items := objects(t, s.call("catalogs.episodes", map[string]any{"ids": []string{}}), "items"); len(items) != 0 {
		t.Fatalf("episodes of no series: %v", items)
	}
	titles := objects(t, s.call("catalogs.episodes", map[string]any{"ids": []string{"tt0903747", "tt0944947"}}), "items")
	if len(titles) == 0 || len(titles) > 2 {
		t.Fatalf("episodes of two series: %d titles", len(titles))
	}
	unique("series with episodes", titles, id)
	for _, title := range titles {
		episodes := objects(t, title, "videos")
		if len(episodes) == 0 {
			t.Fatalf("%s has no episodes", id(title))
		}
		unique("episodes of "+id(title), episodes, id)
	}
}

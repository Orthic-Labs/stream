package streamserver

import (
	"bufio"
	"context"
	"encoding/json"
	"errors"
	"io"
	"net/netip"
	"strings"
	"testing"
	"time"
)

// An in-memory torrent session: the lease rules are tested without a network.
type fakeEngine struct {
	files    []fileMeta
	torrents map[string]*fakeTorrent
	dropped  []string
}

type fakeTorrent struct {
	engine   *fakeEngine
	hash     string
	selected map[int]bool
}

func (e *fakeEngine) add(hash string, _ []string) (torrent, error) {
	if t, ok := e.torrents[hash]; ok {
		return t, nil
	}
	t := &fakeTorrent{engine: e, hash: hash}
	e.torrents[hash] = t
	return t, nil
}

func (e *fakeEngine) get(hash string) (torrent, bool) {
	t, ok := e.torrents[hash]
	if !ok {
		return nil, false
	}
	return t, true
}

func (e *fakeEngine) close() {}

// With no files the metadata never arrives.
func (t *fakeTorrent) metadata(ctx context.Context) ([]fileMeta, error) {
	if len(t.engine.files) == 0 {
		<-ctx.Done()
		return nil, ctx.Err()
	}
	return t.engine.files, nil
}
func (t *fakeTorrent) selectFiles(ids map[int]bool) { t.selected = ids }
func (t *fakeTorrent) resume()                      {}
func (t *fakeTorrent) reader(context.Context, int) (io.ReadSeekCloser, error) {
	return nil, errors.New("no data")
}
func (t *fakeTorrent) drop() {
	delete(t.engine.torrents, t.hash)
	t.engine.dropped = append(t.engine.dropped, t.hash)
}

func testState(free uint64, files ...fileMeta) (*state, *fakeEngine) {
	e := &fakeEngine{files: files, torrents: map[string]*fakeTorrent{}}
	s := newState(e, Limits{KeepFreeBytes: 10, MaxTrackers: 64, OpenTimeout: 50 * time.Millisecond},
		func() (uint64, error) { return free, nil })
	return s, e
}

func openRequest(t *testing.T, s *state, raw string) (opened, error) {
	t.Helper()
	var req map[string]json.RawMessage
	if err := json.Unmarshal([]byte(raw), &req); err != nil {
		t.Fatal(err)
	}
	return s.open(context.Background(), req)
}

var hashA = strings.Repeat("a", 40)

// rk-test: pure
func TestATorrentLivesAsLongAsALeaseOfIt(t *testing.T) {
	s, e := testState(1000, fileMeta{name: "a.mkv", length: 100}, fileMeta{name: "b.mkv", length: 200})
	first, err := openRequest(t, s, `{"infoHash":"`+strings.ToUpper(hashA)+`","fileIdx":0}`)
	if err != nil {
		t.Fatal(err)
	}
	second, err := openRequest(t, s, `{"infoHash":"`+hashA+`","fileIdx":null}`)
	if err != nil {
		t.Fatal(err)
	}
	if second.FileName != "b.mkv" || len(first.Lease) != 64 || first.Lease == second.Lease {
		t.Fatalf("%+v %+v", first, second)
	}
	if got := e.torrents[hashA].selected; !got[0] || !got[1] {
		t.Fatalf("selected %v", got)
	}
	// A refused reopen must not take the file that is playing.
	if _, err := openRequest(t, s, `{"infoHash":"`+hashA+`","fileIdx":9}`); err == nil {
		t.Fatal("out of range was opened")
	}
	s.revoke(first.Lease)
	s.revoke("unknown")
	if len(e.dropped) != 0 {
		t.Fatal("dropped while leased")
	}
	s.revoke(second.Lease)
	if len(e.dropped) != 1 {
		t.Fatalf("dropped %v", e.dropped)
	}
	if _, ok := s.lease(second.Lease); ok {
		t.Fatal("a revoked lease is still served")
	}
}

// rk-test: pure
func TestRefusalsAndTimeoutsLeaveNothingHeld(t *testing.T) {
	s, e := testState(105, fileMeta{name: "a.mkv", length: 100})
	_, err := openRequest(t, s, `{"infoHash":"`+hashA+`"}`)
	var full noSpace
	if !errors.As(err, &full) || len(e.torrents) != 0 || len(s.leases) != 0 {
		t.Fatalf("no room: %v", err)
	}
	s, e = testState(1000)
	_, err = openRequest(t, s, `{"infoHash":"`+hashA+`"}`)
	if !errors.Is(err, errOpenTimeout) || len(e.torrents) != 0 || len(s.opening) != 0 {
		t.Fatalf("timeout: %v", err)
	}
	for _, bad := range []string{`{}`, `{"infoHash":"nothex"}`, `{"infoHash":5}`,
		`{"infoHash":"` + hashA + `","fileIdx":-1}`, `{"infoHash":"` + hashA + `","fileIdx":1.5}`} {
		if _, err := openRequest(t, s, bad); err == nil {
			t.Fatal(bad)
		}
	}
}

// rk-test: pure
func TestAPlayingFileIsNotAskedForItsRoomAgain(t *testing.T) {
	s, _ := testState(1000, fileMeta{name: "a.mkv", length: 100})
	req := `{"infoHash":"` + hashA + `","fileIdx":0}`
	if _, err := openRequest(t, s, req); err != nil {
		t.Fatal(err)
	}
	s.freeSpace = func() (uint64, error) { return 0, nil }
	if _, err := openRequest(t, s, req); err != nil {
		t.Fatal(err)
	}
}

// rk-test: pure
func TestDiskRefusalSaysWhatIsNeeded(t *testing.T) {
	const gb = 1_000_000_000
	if err := roomFor(30*gb, 2*gb, 32*gb); err != nil {
		t.Fatal(err)
	}
	err := roomFor(18_520_000_000, 2*gb, 9*gb)
	if err == nil || !strings.Contains(err.Error(), "needs 21 GB free") || !strings.Contains(err.Error(), "there is 9 GB") {
		t.Fatal(err)
	}
	if roomFor(^uint64(0), 2, 100) == nil {
		t.Fatal("overflow admitted a file")
	}
}

// rk-test: contract
func TestOnlyPublicUDPTrackersPass(t *testing.T) {
	public := netip.MustParseAddr("93.184.216.34")
	lookup := func(_ context.Context, host string) ([]netip.Addr, error) {
		switch host {
		case "inner.example":
			return []netip.Addr{netip.MustParseAddr("10.1.2.3")}, nil
		case "mixed.example":
			return []netip.Addr{public, netip.MustParseAddr("127.0.0.1")}, nil
		case "gone.example":
			return nil, nil
		}
		return []netip.Addr{public}, nil
	}
	var trackers []string
	for _, host := range []string{"127.0.0.1", "127.1", "0x7f.0.0.1", "2130706433", "8.8", "[::1]",
		"[::ffff:127.0.0.1]", "[::ffff:93.184.216.34]", "[64:ff9b::5db8:d822]", "[2002:5db8:d822::1]",
		"[fd00:ec2::254]", "localhost", "a.localhost.", "metadata.google.internal", "10.0.0.1",
		"192.168.1.1", "172.16.0.1", "169.254.169.254", "168.63.129.16", "100.64.0.1", "224.0.0.1",
		"inner.example", "mixed.example", "gone.example", "user@tracker.example", "tracker.example%2f"} {
		trackers = append(trackers, "udp://"+host+":80/announce")
	}
	trackers = append(trackers, "udp://tracker.example/announce", "udp://[2606:4700::80]/announce",
		"udp://tracker.example:0", "udp://tracker.example:70000", "http://tracker.example/announce",
		"https://93.184.216.34:443/announce")
	want := []string{"udp://tracker.example:80/announce", "udp://93.184.216.34:6969",
		"udp://[2606:4700::1111]:6969/announce"}
	got := publicTrackers(context.Background(), append(trackers, want...), lookup)
	if strings.Join(got, " ") != strings.Join(want, " ") {
		t.Fatal(got)
	}
}

// rk-test: pure
func TestTrackersAreCleanedAndCounted(t *testing.T) {
	var raw []json.RawMessage
	err := json.Unmarshal([]byte(`["tracker:udp://tracker.example:80/announce","dht:abcdef",
		"https://t.example/announce","file:///etc/passwd","udp://a b",5,null]`), &raw)
	if err != nil {
		t.Fatal(err)
	}
	if len(cleanTrackers(raw, 1)) != 1 {
		t.Fatal("limit")
	}
	got := strings.Join(cleanTrackers(raw, 64), " ")
	if got != "udp://tracker.example:80/announce https://t.example/announce" {
		t.Fatal(got)
	}
}

// rk-test: pure
func TestRanges(t *testing.T) {
	for _, c := range []struct {
		header     string
		kind       rangeKind
		start, end uint64
	}{
		{"bytes=0-", rangePart, 0, 999},
		{"bytes=100-199", rangePart, 100, 199},
		{"bytes=900-5000", rangePart, 900, 999},
		{"bytes=-100", rangePart, 900, 999},
		{"bytes=-5000", rangePart, 0, 999},
		{"bytes=1000-", rangeUnsatisfiable, 0, 0},
		{"bytes=5-4", rangeUnsatisfiable, 0, 0},
		{"bytes=-0", rangeUnsatisfiable, 0, 0},
		{"bytes=x-", rangeUnsatisfiable, 0, 0},
		{"bytes=5", rangeUnsatisfiable, 0, 0},
		{"bytes=0-1,5-6", rangeFull, 0, 0},
		{"items=0-1", rangeFull, 0, 0},
	} {
		kind, start, end := parseRange(c.header, true, 1000)
		if kind != c.kind || start != c.start || end != c.end {
			t.Fatal(c.header, kind, start, end)
		}
	}
	if kind, _, _ := parseRange("", false, 1000); kind != rangeFull {
		t.Fatal("no header")
	}
	if kind, _, _ := parseRange("bytes=0-", true, 0); kind != rangeUnsatisfiable {
		t.Fatal("empty file")
	}
}

// rk-test: contract
func TestWebOriginsAndForeignHostsAreRefused(t *testing.T) {
	id := strings.Repeat("a", 64)
	for _, c := range []struct {
		head   string
		status int
	}{
		{"GET /s/" + id + " HTTP/1.1\r\nHost: 127.0.0.1:4000\r\nRange: bytes=0-", 0},
		{"GET /s/" + id + " HTTP/1.1\r\nHost: 127.0.0.1:4000\r\nOrigin: null", 403},
		{"GET /s/" + id + " HTTP/1.1\r\nHost: localhost:4000", 403},
		{"GET /s/" + id + " HTTP/1.1\r\nHost: 127.0.0.1:4001", 403},
		{"GET /s/" + id + " HTTP/1.1", 403},
		{"POST /s/" + id + " HTTP/1.1\r\nHost: 127.0.0.1:4000", 405},
		{"GET /s/../etc HTTP/1.1\r\nHost: 127.0.0.1:4000", 404},
		{"GET /s/" + strings.ToUpper(id) + " HTTP/1.1\r\nHost: 127.0.0.1:4000", 404},
		{"GET /s/" + id + "?x HTTP/1.1\r\nHost: 127.0.0.1:4000", 404},
	} {
		head, ok := parseHead(c.head)
		if !ok {
			t.Fatal(c.head)
		}
		if _, status, _ := check(head, 4000); status != c.status {
			t.Fatal(c.head, status)
		}
	}
	for _, bad := range []string{"GET / HTTP/1.1\r\nHost: a\r\nHost: b", "GET / HTTP/1.1\r\nOrigin: a\r\norigin: b",
		"GET / HTTP/1.1\r\nRange: a\r\nRange: b", "GET / FTP/1.0", "garbage", "GET / HTTP/1.1\r\nBad Name: x"} {
		if _, ok := parseHead(bad); ok {
			t.Fatal(bad)
		}
	}
	if _, err := readHead(strings.NewReader(strings.Repeat("x", 5000)), 1024); err == nil {
		t.Fatal("an oversized head was read")
	}
}

// rk-test: pure
func TestAnOversizedControlLineIsDroppedAndTheNextIsRead(t *testing.T) {
	input := "not json\n" + strings.Repeat("x", maxLine+1) + "\n{\"id\":7,\"cmd\":\"open\"}\n5\n"
	var opens, others int
	control(bufio.NewReader(strings.NewReader(input)), func(any) { others++ },
		func(id json.RawMessage, _ map[string]json.RawMessage) {
			if string(id) == "7" {
				opens++
			}
		}, func(string) {})
	if opens != 1 || others != 1 {
		t.Fatal(opens, others)
	}
}

// rk-test: pure
func TestArguments(t *testing.T) {
	dir := t.TempDir()
	if got, _, err := parseArgs([]string{"--cache-dir", dir}); err != nil || got != dir {
		t.Fatal(got, err)
	}
	if _, versionOnly, err := parseArgs([]string{"--version"}); err != nil || !versionOnly {
		t.Fatal(err)
	}
	for _, bad := range [][]string{{}, {"--cache-dir", "relative"}, {"--cache-dir"}, {"--listen", "0.0.0.0"}} {
		if _, _, err := parseArgs(bad); err == nil {
			t.Fatal(bad)
		}
	}
}

package streamserver

// The torrent session over github.com/anacrolix/torrent (MPL-2.0, unmodified).

import (
	"context"
	"encoding/hex"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path"
	"path/filepath"
	"strings"
	"sync"

	"github.com/anacrolix/generics"
	at "github.com/anacrolix/torrent"
	"github.com/anacrolix/torrent/metainfo"
	"github.com/anacrolix/torrent/storage"
)

// Bytes ahead of a read head that are asked for first. A tuning value: measure before changing it.
const readaheadBytes = 32 << 20

type anacrolixEngine struct {
	cacheDir string

	mu sync.Mutex
	// Created on the first `open`: no DHT, peer listener or tracker socket exists before a torrent is asked for.
	client   *at.Client
	torrents map[string]*anacrolixTorrent
	closed   bool
}

func newAnacrolixEngine(cacheDir string) *anacrolixEngine {
	return &anacrolixEngine{cacheDir: cacheDir, torrents: map[string]*anacrolixTorrent{}}
}

func clientConfig(ipv4Only bool) *at.ClientConfig {
	cfg := at.NewDefaultClientConfig()
	cfg.ListenPort = 0
	cfg.DisableIPv6 = ipv4Only
	// No UPnP port mapping, and nothing that fetches from an address a torrent or a peer chooses.
	cfg.NoDefaultPortForwarding = true
	cfg.DisableWebseeds = true
	cfg.DisableWebtorrent = true
	// As the librqbit session: a held torrent keeps uploading.
	cfg.Seed = true
	// UDP trackers only, and every datagram to one is checked against the address policy.
	cfg.TrackerListenPacket = listenPublicOnly
	cfg.TrackerDialContext = func(context.Context, string, string) (net.Conn, error) {
		return nil, errors.New("HTTP trackers are not used")
	}
	return cfg
}

// session returns the client, creating it. The caller holds mu.
func (e *anacrolixEngine) session() (*at.Client, error) {
	if e.closed {
		return nil, errors.New("shutting down")
	}
	if e.client != nil {
		return e.client, nil
	}
	// Dual-stack first; a machine with IPv6 disabled gets an IPv4-only session instead of none.
	// Without a default storage the library opens a piece-completion database in the working directory.
	// Every torrent brings its own storage; this one only keeps that database from being made.
	fallback := storage.NewFileOpts(storage.NewFileClientOpts{ClientBaseDir: e.cacheDir, PieceCompletion: storage.NewMapPieceCompletion()})
	open := func(ipv4Only bool) (*at.Client, error) {
		cfg := clientConfig(ipv4Only)
		cfg.DefaultStorage = fallback
		return at.NewClient(cfg)
	}
	client, err := open(false)
	if err != nil {
		client, err = open(true)
	}
	if err != nil {
		return nil, fmt.Errorf("torrent session: %w", err)
	}
	e.client = client
	return client, nil
}

func (e *anacrolixEngine) add(infoHash string, trackers []string) (torrent, error) {
	raw, err := hex.DecodeString(infoHash)
	var hash metainfo.Hash
	if err != nil || len(raw) != len(hash) {
		return nil, errors.New("bad info hash")
	}
	copy(hash[:], raw)
	// One tier each, so every tracker is asked.
	var tiers [][]string
	for _, t := range trackers {
		tiers = append(tiers, []string{t})
	}

	e.mu.Lock()
	defer e.mu.Unlock()
	client, err := e.session()
	if err != nil {
		return nil, err
	}
	if have, ok := e.torrents[infoHash]; ok {
		have.t.AddTrackers(tiers)
		return have, nil
	}
	dir := filepath.Join(e.cacheDir, infoHash)
	spec := &at.TorrentSpec{Trackers: tiers}
	spec.InfoHash = hash
	// Storage and piece completion belong to this one add: a completion record that outlived the deleted files
	// would offer a re-added torrent data that is not on the disk. Nothing is persisted between runs.
	spec.Storage = storage.NewFileOpts(storage.NewFileClientOpts{
		ClientBaseDir:   dir,
		PieceCompletion: storage.NewMapPieceCompletion(),
		UsePartFiles:    generics.Some(false),
		DisableMmap:     true,
		FilePerm:        generics.Some[os.FileMode](0o600),
		DirPerm:         generics.Some[os.FileMode](0o700),
	})
	t, _, err := client.AddTorrentSpec(spec)
	if err != nil {
		return nil, err
	}
	added := &anacrolixTorrent{engine: e, infoHash: infoHash, dir: dir, t: t}
	e.torrents[infoHash] = added
	return added, nil
}

func (e *anacrolixEngine) get(infoHash string) (torrent, bool) {
	e.mu.Lock()
	defer e.mu.Unlock()
	t, ok := e.torrents[infoHash]
	if !ok {
		return nil, false
	}
	return t, true
}

func (e *anacrolixEngine) close() {
	e.mu.Lock()
	defer e.mu.Unlock()
	e.closed = true
	if e.client != nil {
		for _, err := range e.client.Close() {
			fmt.Fprintf(os.Stderr, "stream-server: closing the torrent session: %v\n", err)
		}
	}
}

type anacrolixTorrent struct {
	engine        *anacrolixEngine
	infoHash, dir string
	t             *at.Torrent

	mu sync.Mutex
	// files is indexed by `fileIdx`; nil entries are padding files.
	files []*at.File
}

func (a *anacrolixTorrent) metadata(ctx context.Context) ([]fileMeta, error) {
	select {
	case <-a.t.GotInfo():
	case <-a.t.Closed():
		return nil, errors.New("torrent was dropped")
	case <-ctx.Done():
		return nil, ctx.Err()
	}
	info := a.t.Info()
	have := a.t.Files()
	var metas []fileMeta
	var files []*at.File
	if info.HasV1() {
		// `fileIdx` counts the v1 file list, padding files included, as librqbit does. The library's own list
		// of a hybrid torrent comes from the v2 tree and leaves them out, so match by position in the data.
		for fi := range info.UpvertedV1Files() {
			meta := fileMeta{length: uint64(fi.Length), padding: strings.ContainsRune(fi.Attr, 'p')}
			var file *at.File
			if !meta.padding {
				for _, f := range have {
					if f.Offset() == fi.TorrentOffset && f.Length() == fi.Length {
						file = f
						break
					}
				}
				if file == nil {
					return nil, errors.New("torrent file lists disagree")
				}
				meta.name = path.Base(file.Path())
			}
			metas = append(metas, meta)
			files = append(files, file)
		}
	} else {
		for _, f := range have {
			metas = append(metas, fileMeta{name: path.Base(f.Path()), length: uint64(f.Length())})
			files = append(files, f)
		}
	}
	a.mu.Lock()
	a.files = files
	a.mu.Unlock()
	return metas, nil
}

func (a *anacrolixTorrent) selectFiles(ids map[int]bool) {
	a.mu.Lock()
	defer a.mu.Unlock()
	// Raise the selected ones first, then lower the rest, so a shared file is never briefly dropped.
	for i, f := range a.files {
		if f != nil && ids[i] {
			f.SetPriority(at.PiecePriorityNormal)
		}
	}
	for i, f := range a.files {
		if f != nil && !ids[i] {
			f.SetPriority(at.PiecePriorityNone)
		}
	}
}

func (a *anacrolixTorrent) resume() { a.t.AllowDataDownload() }

func (a *anacrolixTorrent) reader(ctx context.Context, id int) (io.ReadSeekCloser, error) {
	a.mu.Lock()
	defer a.mu.Unlock()
	select {
	case <-a.t.Closed():
		return nil, errors.New("torrent was dropped")
	default:
	}
	if id < 0 || id >= len(a.files) || a.files[id] == nil {
		return nil, errors.New("no such file")
	}
	r := a.files[id].NewReader()
	// Not SetResponsive: only data whose piece hash was verified is served.
	r.SetContext(ctx)
	r.SetReadahead(readaheadBytes)
	return r, nil
}

func (a *anacrolixTorrent) drop() {
	a.engine.mu.Lock()
	defer a.engine.mu.Unlock()
	delete(a.engine.torrents, a.infoHash)
	a.t.Drop()
	removeTree(a.dir)
}

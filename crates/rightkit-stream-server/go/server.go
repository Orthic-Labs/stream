// Package streamserver is the Go form of the stream-server sidecar in crates/rightkit-stream-server: the same
// command line, the same JSON lines on stdin and stdout, the same loopback HTTP, over anacrolix/torrent.
// The supervisor (`StreamServer` in the Rust crate's client.rs) drives either one without a change.
package streamserver

import (
	"bufio"
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode/utf8"
)

// Limits are the ones the application chooses for its sidecar.
type Limits struct {
	// Bytes left free on the disk, whatever is opened: a file that would leave less is refused (`no_space`).
	KeepFreeBytes uint64
	// HTTP connections served at once; further ones wait.
	MaxConnections int
	// Largest HTTP request head.
	MaxHeadBytes int
	// Time a client has to send its whole request head.
	HeadTimeout time.Duration
	// Most tracker URLs taken from one `open`.
	MaxTrackers int
	// How long resolving a magnet may take before `open` fails.
	OpenTimeout time.Duration
}

// Longest control line in either direction.
const maxLine = 1024 * 1024

// fileMeta is one file of a torrent. Its position in the list is the add-on's `fileIdx`.
type fileMeta struct {
	name    string
	length  uint64
	padding bool
}

type torrent interface {
	// metadata waits for the torrent's file list.
	metadata(ctx context.Context) ([]fileMeta, error)
	// selectFiles downloads exactly these files.
	selectFiles(ids map[int]bool)
	// resume restarts a torrent that stopped on an error (a full disk).
	resume()
	// reader is a new read head on one file. Reads block until the data is there.
	reader(ctx context.Context, id int) (io.ReadSeekCloser, error)
	// drop leaves the swarm and removes the torrent's files.
	drop()
}

type engine interface {
	add(infoHash string, trackers []string) (torrent, error)
	get(infoHash string) (torrent, bool)
	close()
}

type lease struct {
	infoHash string
	torrent  torrent
	fileID   int
	length   uint64
	fileName string
}

type state struct {
	engine    engine
	limits    Limits
	lookup    lookupFunc
	freeSpace func() (uint64, error)
	port      int

	// mu guards opening and closed. It is also held while a torrent is deleted or its file selection changed,
	// so neither happens under an open or a revoke of the same torrent. Take it before leaseMu, never after.
	mu      sync.Mutex
	opening map[string]int
	closed  bool

	leaseMu sync.Mutex
	leases  map[string]*lease
}

func newState(e engine, limits Limits, freeSpace func() (uint64, error)) *state {
	return &state{
		engine:    e,
		limits:    limits,
		lookup:    systemLookup,
		freeSpace: freeSpace,
		opening:   map[string]int{},
		leases:    map[string]*lease{},
	}
}

func (s *state) lease(id string) (*lease, bool) {
	s.leaseMu.Lock()
	defer s.leaseMu.Unlock()
	l, ok := s.leases[id]
	return l, ok
}

type noSpace struct{ needed, free uint64 }

func (e noSpace) Error() string {
	const gb = 1_000_000_000
	needed := e.needed / gb
	if e.needed%gb != 0 {
		needed++
	}
	return fmt.Sprintf("Not enough disk space. This stream needs %d GB free while it plays, and there is %d GB.", needed, e.free/gb)
}

func roomFor(length, keepFree, free uint64) error {
	needed := length + keepFree
	if needed < length {
		needed = ^uint64(0)
	}
	if needed > free {
		return noSpace{needed, free}
	}
	return nil
}

// validInfoHash is a 40-character hex info hash, lower-cased.
func validInfoHash(v string) (string, bool) {
	if len(v) != 40 {
		return "", false
	}
	if _, err := hex.DecodeString(v); err != nil {
		return "", false
	}
	return strings.ToLower(v), true
}

// pickFile is the add-on's file, or without an index the largest one (the last of equals).
func pickFile(files []fileMeta, idx *uint64) (int, error) {
	if idx != nil {
		if *idx >= uint64(len(files)) {
			return 0, errors.New("fileIdx is out of range")
		}
		if files[*idx].padding {
			return 0, errors.New("fileIdx names a padding file")
		}
		return int(*idx), nil
	}
	best := -1
	for i, f := range files {
		if !f.padding && (best < 0 || f.length >= files[best].length) {
			best = i
		}
	}
	if best < 0 {
		return 0, errors.New("torrent has no files")
	}
	return best, nil
}

func newLeaseID() (string, error) {
	var b [32]byte
	if _, err := rand.Read(b[:]); err != nil {
		return "", fmt.Errorf("random: %w", err)
	}
	return hex.EncodeToString(b[:]), nil
}

type opened struct {
	Lease    string `json:"lease"`
	FileName string `json:"fileName"`
	Length   uint64 `json:"length"`
}

var errOpenTimeout = errors.New("no peers delivered the torrent metadata in time")

// open answers one `open` request.
func (s *state) open(parent context.Context, req map[string]json.RawMessage) (opened, error) {
	var raw string
	var infoHash string
	ok := json.Unmarshal(req["infoHash"], &raw) == nil
	if ok {
		infoHash, ok = validInfoHash(raw)
	}
	if !ok {
		return opened{}, errors.New("infoHash must be 40 hex characters")
	}
	var fileIdx *uint64
	if v := string(req["fileIdx"]); v != "" && v != "null" {
		n, err := strconv.ParseUint(v, 10, 64)
		if err != nil {
			return opened{}, errors.New("fileIdx must be a number")
		}
		fileIdx = &n
	}
	var list []json.RawMessage
	if json.Unmarshal(req["trackers"], &list) != nil {
		list = nil
	}
	trackers := cleanTrackers(list, s.limits.MaxTrackers)

	s.claim(infoHash)
	// Also after a refusal or a timeout: the torrent leaves the session unless a lease or another open holds it.
	defer s.release(infoHash)
	ctx, cancel := context.WithTimeout(parent, s.limits.OpenTimeout)
	defer cancel()
	result, err := s.addAndLease(ctx, infoHash, fileIdx, publicTrackers(ctx, trackers, s.lookup))
	if err != nil && errors.Is(ctx.Err(), context.DeadlineExceeded) {
		return opened{}, errOpenTimeout
	}
	return result, err
}

func (s *state) addAndLease(ctx context.Context, infoHash string, fileIdx *uint64, trackers []string) (opened, error) {
	if err := ctx.Err(); err != nil {
		return opened{}, err
	}
	t, err := s.engine.add(infoHash, trackers)
	if err != nil {
		return opened{}, err
	}
	files, err := t.metadata(ctx)
	if err != nil {
		return opened{}, err
	}
	id, err := pickFile(files, fileIdx)
	if err != nil {
		return opened{}, err
	}
	file := files[id]
	// The whole file is on the disk while it plays. One that is already playing has its room.
	playing := false
	s.leaseMu.Lock()
	for _, l := range s.leases {
		playing = playing || (l.infoHash == infoHash && l.fileID == id)
	}
	s.leaseMu.Unlock()
	if !playing {
		free, err := s.freeSpace()
		if err != nil {
			return opened{}, fmt.Errorf("free disk space: %w", err)
		}
		if err := roomFor(file.length, s.limits.KeepFreeBytes, free); err != nil {
			return opened{}, err
		}
	}
	leaseID, err := newLeaseID()
	if err != nil {
		return opened{}, err
	}

	// Select this file together with the files other leases of this torrent are reading.
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := ctx.Err(); err != nil {
		return opened{}, err
	}
	if s.closed {
		return opened{}, errors.New("shutting down")
	}
	s.leaseMu.Lock()
	defer s.leaseMu.Unlock()
	only := map[int]bool{id: true}
	for _, l := range s.leases {
		if l.infoHash == infoHash {
			only[l.fileID] = true
		}
	}
	t.resume()
	t.selectFiles(only)
	s.leases[leaseID] = &lease{infoHash: infoHash, torrent: t, fileID: id, length: file.length, fileName: file.name}
	return opened{Lease: leaseID, FileName: file.name, Length: file.length}, nil
}

func (s *state) claim(infoHash string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.opening[infoHash]++
}

func (s *state) release(infoHash string) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.opening[infoHash]--; s.opening[infoHash] <= 0 {
		delete(s.opening, infoHash)
	}
	s.deleteIfUnused(infoHash)
}

// deleteIfUnused deletes a torrent no lease and no open holds. The caller holds mu.
func (s *state) deleteIfUnused(infoHash string) {
	if s.opening[infoHash] > 0 {
		return
	}
	s.leaseMu.Lock()
	for _, l := range s.leases {
		if l.infoHash == infoHash {
			s.leaseMu.Unlock()
			return
		}
	}
	s.leaseMu.Unlock()
	if t, ok := s.engine.get(infoHash); ok {
		t.drop()
	}
}

func (s *state) revoke(id string) {
	s.leaseMu.Lock()
	l, ok := s.leases[id]
	delete(s.leases, id)
	s.leaseMu.Unlock()
	if !ok {
		return
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	s.deleteIfUnused(l.infoHash)
}

// shutdown drops every torrent and its files.
func (s *state) shutdown() {
	s.mu.Lock()
	defer s.mu.Unlock()
	s.closed = true
	s.leaseMu.Lock()
	hashes := map[string]bool{}
	for _, l := range s.leases {
		hashes[l.infoHash] = true
	}
	clear(s.leases)
	s.leaseMu.Unlock()
	for hash := range hashes {
		if t, ok := s.engine.get(hash); ok {
			t.drop()
		}
	}
	s.engine.close()
}

// parseArgs returns the cache directory, or versionOnly when `--version` asked for the version only.
func parseArgs(args []string) (cacheDir string, versionOnly bool, err error) {
	for i := 0; i < len(args); i++ {
		switch args[i] {
		case "--cache-dir":
			cacheDir = ""
			if i+1 < len(args) {
				i++
				cacheDir = args[i]
			}
		case "--version":
			return "", true, nil
		default:
			return "", false, fmt.Errorf("unknown argument %s", args[i])
		}
	}
	if cacheDir == "" {
		return "", false, errors.New("--cache-dir is required")
	}
	if !filepath.IsAbs(cacheDir) {
		return "", false, errors.New("--cache-dir must be absolute")
	}
	return cacheDir, false, nil
}

// Main is the whole sidecar process: `version` is what `--version` prints. It returns the exit code.
func Main(version string, limits Limits) int {
	cacheDir, versionOnly, err := parseArgs(os.Args[1:])
	if err == nil && versionOnly {
		out, _ := json.Marshal(map[string]string{"version": version})
		fmt.Println(string(out))
		return 0
	}
	if err == nil {
		err = serve(cacheDir, limits, os.Stdin, os.Stdout)
	}
	if err != nil {
		fmt.Fprintf(os.Stderr, "stream-server: %v\n", err)
		return 1
	}
	return 0
}

// serve runs until the input closes or asks for a shutdown, then removes every torrent and its files.
func serve(cacheDir string, limits Limits, input io.Reader, output io.Writer) error {
	if err := os.MkdirAll(cacheDir, 0o700); err != nil {
		return err
	}
	// Anything left by an earlier run is stale: no lease can name it any more.
	clearDir(cacheDir)

	listener, err := net.Listen("tcp4", "127.0.0.1:0")
	if err != nil {
		return err
	}
	defer listener.Close()
	s := newState(newAnacrolixEngine(cacheDir), limits, func() (uint64, error) { return availableSpace(cacheDir) })
	s.port = listener.Addr().(*net.TCPAddr).Port
	go s.serveHTTP(listener)

	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	var outMu sync.Mutex
	write := func(value any) {
		line, err := json.Marshal(value)
		if err == nil && len(line) >= maxLine {
			err = errors.New("answer too large")
		}
		if err == nil {
			outMu.Lock()
			defer outMu.Unlock()
			_, err = output.Write(append(line, '\n'))
		}
		if err != nil {
			fmt.Fprintf(os.Stderr, "stream-server: could not write an answer: %v\n", err)
		}
	}
	write(map[string]any{"ready": true, "port": s.port})

	control(bufio.NewReader(input), write, func(id json.RawMessage, req map[string]json.RawMessage) {
		go func() {
			result, err := s.open(ctx, req)
			var full noSpace
			switch {
			case err == nil:
				write(map[string]any{"id": id, "ok": result})
			case errors.As(err, &full):
				write(errorAnswer(id, "no_space", err.Error()))
			case errors.Is(err, errOpenTimeout):
				write(errorAnswer(id, "open_timeout", err.Error()))
			default:
				write(errorAnswer(id, "open_failed", err.Error()))
			}
		}()
	}, s.revoke)

	cancel()
	s.shutdown()
	clearDir(cacheDir)
	return nil
}

func errorAnswer(id json.RawMessage, code, message string) any {
	return map[string]any{"id": id, "error": map[string]string{"code": code, "message": message}}
}

// readLine is the next line without its newline. A line longer than maxLine is consumed and reported as
// tooLong, so the next one starts clean.
func readLine(r *bufio.Reader) (line []byte, tooLong bool, err error) {
	for {
		part, err := r.ReadSlice('\n')
		if !tooLong {
			line = append(line, part...)
			if len(bytes.TrimSuffix(line, []byte{'\n'})) > maxLine {
				tooLong, line = true, nil
			}
		}
		switch {
		case errors.Is(err, bufio.ErrBufferFull):
			continue
		case errors.Is(err, io.EOF) && (len(line) > 0 || tooLong):
			return line, tooLong, nil
		default:
			return bytes.TrimSuffix(line, []byte{'\n'}), tooLong, err
		}
	}
}

// control reads requests until the input ends, is not UTF-8, or asks for a shutdown.
func control(r *bufio.Reader, write func(any), open func(json.RawMessage, map[string]json.RawMessage), revoke func(string)) {
	for {
		line, tooLong, err := readLine(r)
		if err != nil {
			return
		}
		if tooLong {
			continue
		}
		if !utf8.Valid(line) {
			return
		}
		// Not one JSON frame: dropped.
		if !json.Valid(line) {
			continue
		}
		var req map[string]json.RawMessage
		if json.Unmarshal(line, &req) != nil {
			req = nil
		}
		id := req["id"]
		if id == nil {
			id = json.RawMessage("null")
		}
		var cmd string
		if json.Unmarshal(req["cmd"], &cmd) != nil {
			cmd = ""
		}
		switch cmd {
		case "shutdown":
			return
		case "open":
			open(id, req)
		case "revoke":
			var leaseID string
			if json.Unmarshal(req["lease"], &leaseID) != nil {
				leaseID = ""
			}
			revoke(leaseID)
			write(map[string]any{"id": id, "ok": map[string]any{}})
		default:
			write(errorAnswer(id, "unknown_command", "unknown command"))
		}
	}
}

// removeTree removes a directory tree and does not follow links. Windows refuses a file that is still open, so
// it is tried again while the torrent library lets go.
func removeTree(path string) {
	var err error
	for range 40 {
		if err = os.RemoveAll(path); err == nil {
			return
		}
		time.Sleep(50 * time.Millisecond)
	}
	fmt.Fprintf(os.Stderr, "stream-server: could not clear the cache: %v\n", err)
}

func clearDir(dir string) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return
	}
	for _, e := range entries {
		removeTree(filepath.Join(dir, e.Name()))
	}
}

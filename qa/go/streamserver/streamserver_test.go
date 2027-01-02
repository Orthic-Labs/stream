// The built stream-server sidecar, black-box: its command line, its stdin/stdout protocol and its loopback listener.
// STREAM_SERVER names the program. Nothing here asks for a torrent that exists, so no network peer or account is used.
package streamserver

import (
	"bufio"
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"io"
	"net"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strings"
	"testing"
	"time"

	"github.com/Orthic-Labs/stream/qa/internal/streamapp"
	"github.com/bogusyogi/rightkit/qa/go/journeys"
)

const (
	// The longest control line of the protocol.
	maxLine = 1024 * 1024
	wait    = 10 * time.Second
)

func TestMain(m *testing.M) {
	flag.Parse()
	journeys.RefuseTimeout(streamapp.Arm)
	os.Exit(m.Run())
}

func TestStreamServer(t *testing.T) {
	journeys.Gate(t, streamapp.Arm, "the built stream server was not asked for")
	exe, err := streamapp.File("STREAM_SERVER")
	if err != nil {
		t.Fatal(err)
	}
	t.Run("Version", func(t *testing.T) { version(t, exe) })
	t.Run("Arguments", func(t *testing.T) { arguments(t, exe) })
	t.Run("StaleCacheAndEndOfInput", func(t *testing.T) { staleCacheAndEndOfInput(t, exe) })
	t.Run("Shutdown", func(t *testing.T) { shutdown(t, exe) })
	t.Run("ControlChannel", func(t *testing.T) { controlChannel(t, exe) })
	t.Run("HTTPRefusals", func(t *testing.T) { httpRefusals(t, exe) })
}

// once runs the program to its end with no input, and returns its output and exit code.
func once(t *testing.T, exe string, args ...string) (string, string, int) {
	t.Helper()
	ctx, cancel := context.WithTimeout(context.Background(), wait)
	defer cancel()
	var out, errs bytes.Buffer
	cmd := exec.CommandContext(ctx, exe, args...)
	cmd.Dir = t.TempDir()
	cmd.Stdout, cmd.Stderr = &out, &errs
	err := cmd.Run()
	if ctx.Err() != nil {
		t.Fatalf("%q did not end", args)
	}
	var exit *exec.ExitError
	if errors.As(err, &exit) {
		return out.String(), errs.String(), exit.ExitCode()
	}
	if err != nil {
		t.Fatal(err)
	}
	return out.String(), errs.String(), 0
}

func version(t *testing.T, exe string) {
	raw, err := os.ReadFile(filepath.Join("..", "..", "..", "crates", "stream-server", "Cargo.toml"))
	if err != nil {
		t.Fatal(err)
	}
	named := regexp.MustCompile(`(?m)^version = "([^"]+)"`).FindSubmatch(raw)
	if named == nil {
		t.Fatal("the stream server's manifest names no version")
	}
	out, errs, code := once(t, exe, "--version")
	var answer struct {
		Version string `json:"version"`
	}
	if err = json.Unmarshal([]byte(out), &answer); code != 0 || err != nil || answer.Version != string(named[1]) {
		t.Fatalf("--version: exit %d, %q %q, want version %s", code, out, errs, named[1])
	}
}

func arguments(t *testing.T, exe string) {
	dir := t.TempDir()
	for _, args := range [][]string{
		{},
		{"--cache-dir"},
		{"--cache-dir", "relative"},
		{"--listen", "0.0.0.0"},
		{"--cache-dir", dir, "--listen", "0.0.0.0"},
	} {
		out, errs, code := once(t, exe, args...)
		if code != 1 || out != "" || !strings.HasPrefix(errs, "stream-server: ") {
			t.Errorf("%q: exit %d, stdout %q, stderr %q", args, code, out, errs)
		}
	}
}

type sidecar struct {
	input  io.WriteCloser
	lines  chan []byte
	exited chan error
	port   int
}

// start runs the sidecar on cache and reads its ready line.
func start(t *testing.T, exe, cache string) *sidecar {
	t.Helper()
	cmd := exec.Command(exe, "--cache-dir", cache)
	input, err := cmd.StdinPipe()
	if err != nil {
		t.Fatal(err)
	}
	output, err := cmd.StdoutPipe()
	if err != nil {
		t.Fatal(err)
	}
	if err = cmd.Start(); err != nil {
		t.Fatal(err)
	}
	s := &sidecar{input: input, lines: make(chan []byte, 16), exited: make(chan error, 1)}
	stopped := make(chan struct{})
	go func() {
		read := bufio.NewReader(output)
		for {
			line, err := read.ReadBytes('\n')
			if err != nil {
				break
			}
			s.lines <- line
		}
		close(s.lines)
		// Wait closes the pipe, so it follows the last read.
		s.exited <- cmd.Wait()
		close(stopped)
	}()
	t.Cleanup(func() {
		select {
		case <-stopped:
			return
		default:
		}
		if err := cmd.Process.Kill(); err != nil && !errors.Is(err, os.ErrProcessDone) {
			t.Error(err)
		}
		select {
		case <-stopped:
		case <-time.After(wait):
			t.Error("the sidecar was not stopped")
		}
	})
	ready := s.answer(t)
	port, _ := ready["port"].(float64)
	if ready["ready"] != true || port < 1 || port > 65535 {
		t.Fatalf("not a ready line: %v", ready)
	}
	s.port = int(port)
	return s
}

func (s *sidecar) answer(t *testing.T) map[string]any {
	t.Helper()
	select {
	case line, open := <-s.lines:
		var answer map[string]any
		if !open {
			t.Fatal("the sidecar's output ended")
		}
		if err := json.Unmarshal(line, &answer); err != nil {
			t.Fatalf("%q: %v", line, err)
		}
		return answer
	case <-time.After(wait):
		t.Fatal("no answer in time")
		return nil
	}
}

func (s *sidecar) send(t *testing.T, text string) {
	t.Helper()
	if _, err := io.WriteString(s.input, text); err != nil {
		t.Fatal(err)
	}
}

// ends requires a successful exit.
func (s *sidecar) ends(t *testing.T) {
	t.Helper()
	select {
	case err := <-s.exited:
		if err != nil {
			t.Fatal(err)
		}
	case <-time.After(wait):
		t.Fatal("the sidecar did not exit")
	}
}

// stale writes what an earlier run could have left: a file and a folder with a file in it.
func stale(t *testing.T, cache string) []string {
	t.Helper()
	file, folder := filepath.Join(cache, "stale"), filepath.Join(cache, "old")
	if err := os.Mkdir(folder, 0o700); err != nil {
		t.Fatal(err)
	}
	for _, path := range []string{file, filepath.Join(folder, "part")} {
		if err := os.WriteFile(path, []byte("x"), 0o600); err != nil {
			t.Fatal(err)
		}
	}
	return []string{file, folder}
}

func gone(t *testing.T, paths []string) {
	t.Helper()
	for _, path := range paths {
		if _, err := os.Stat(path); !errors.Is(err, os.ErrNotExist) {
			t.Errorf("%s was not removed: %v", path, err)
		}
	}
}

func staleCacheAndEndOfInput(t *testing.T, exe string) {
	cache := t.TempDir()
	before := stale(t, cache)
	s := start(t, exe, cache)
	gone(t, before)
	during := stale(t, cache)
	if err := s.input.Close(); err != nil {
		t.Fatal(err)
	}
	s.ends(t)
	gone(t, during)
}

func shutdown(t *testing.T, exe string) {
	s := start(t, exe, t.TempDir())
	s.send(t, `{"id":0,"cmd":"shutdown"}`+"\n")
	s.ends(t)
}

func controlChannel(t *testing.T, exe string) {
	s := start(t, exe, t.TempDir())
	refused := func(id int, request, code, message string) {
		t.Helper()
		s.send(t, request+"\n")
		answer := s.answer(t)
		problem, _ := answer["error"].(map[string]any)
		said, _ := problem["message"].(string)
		if answer["id"] != float64(id) || problem["code"] != code || !strings.Contains(said, message) {
			t.Fatalf("%s: %v", request, answer)
		}
	}
	// Junk and an oversized line are dropped: the next answer is the next request's.
	s.send(t, "not json\n"+strings.Repeat("x", maxLine+1)+"\n")
	refused(7, `{"id":7,"cmd":"open","infoHash":"nothex"}`, "open_failed", "40 hex")
	refused(8, `{"id":8,"cmd":"open","infoHash":"`+strings.Repeat("z", 40)+`"}`, "open_failed", "40 hex")
	refused(9, `{"id":9,"cmd":"open","infoHash":"`+strings.Repeat("a", 40)+`","fileIdx":"0"}`, "open_failed", "fileIdx")
	refused(10, `{"id":10,"cmd":"listen"}`, "unknown_command", "unknown command")
	s.send(t, `{"id":11,"cmd":"revoke","lease":"`+strings.Repeat("0", 64)+`"}`+"\n")
	answer := s.answer(t)
	if ok, isObject := answer["ok"].(map[string]any); answer["id"] != float64(11) || !isObject || len(ok) != 0 {
		t.Fatalf("revoke of an unknown lease: %v", answer)
	}
}

// exchange sends one raw request and returns what came back before the server closed.
func exchange(t *testing.T, port int, raw string) string {
	t.Helper()
	socket, err := net.DialTimeout("tcp", fmt.Sprintf("127.0.0.1:%d", port), wait)
	if err != nil {
		t.Fatal(err)
	}
	defer socket.Close()
	if err = socket.SetDeadline(time.Now().Add(5 * time.Second)); err != nil {
		t.Fatal(err)
	}
	if _, err = io.WriteString(socket, raw); err != nil {
		t.Fatal(err)
	}
	// A read that ends early (the server closes after its answer) keeps what arrived; the caller judges it.
	out, err := io.ReadAll(socket)
	if err != nil {
		t.Logf("read ended early: %v", err)
	}
	return string(out)
}

func httpRefusals(t *testing.T, exe string) {
	s := start(t, exe, t.TempDir())
	lease := strings.Repeat("a", 64)
	host := fmt.Sprintf("127.0.0.1:%d", s.port)
	expect := func(status int, line string, headers ...string) {
		t.Helper()
		raw := line + "\r\n"
		for _, header := range headers {
			raw += header + "\r\n"
		}
		got := exchange(t, s.port, raw+"\r\n")
		if !strings.HasPrefix(got, fmt.Sprintf("HTTP/1.1 %d ", status)) ||
			strings.Contains(strings.ToLower(got), "access-control") {
			t.Errorf("%q: want %d, got %q", raw, status, got)
		}
	}
	get := "GET /s/" + lease + " HTTP/1.1"
	own := "Host: " + host

	// Nothing is leased, so a well-formed request finds nothing.
	expect(404, get, own)
	expect(404, get, own, "Range: bytes=0-")
	expect(404, "HEAD /s/"+lease+" HTTP/1.1", own)
	// A web page is refused, whatever it calls its origin.
	expect(403, get, own, "Origin: https://www.example.com")
	expect(403, get, own, "Origin: null")
	// So is any other name for the listener.
	for _, other := range []string{
		fmt.Sprintf("localhost:%d", s.port),
		fmt.Sprintf("127.0.0.1:%d", s.port+1),
		"127.0.0.1",
		"www.example.com",
	} {
		expect(403, get, "Host: "+other)
	}
	expect(403, get)
	expect(405, "PUT /s/"+lease+" HTTP/1.1", own)
	expect(405, "POST /s/"+lease+" HTTP/1.1", own)
	for _, path := range []string{"/", "/s/", "/s/../etc", "/s/ABC", "/s/" + lease + "/x", "/s/" + lease + "?x"} {
		expect(404, "GET "+path+" HTTP/1.1", own)
	}
	expect(400, "garbage")
	expect(400, "GET / FTP/1.0", own)
	expect(400, get, own, own)
	expect(400, get, own, "Origin: a", "origin: b")
	expect(400, get, own, "Range: bytes=0-1", "Range: bytes=2-3")
}

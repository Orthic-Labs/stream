package streamserver

// The only network surface for the player: GET/HEAD /s/<lease> on 127.0.0.1. A port of
// crates/rightkit-stream-server/src/server/http.rs. net/http is not used: it accepts requests this refuses.

import (
	"bytes"
	"context"
	"errors"
	"fmt"
	"io"
	"net"
	"os"
	"strconv"
	"strings"
	"time"
	"unicode/utf8"
)

// Copy buffer for loopback media streaming (fewer syscalls for high-bitrate 4K seeks and reads).
const streamCopyBufBytes = 256 * 1024

func (s *state) serveHTTP(listener net.Listener) {
	permits := make(chan struct{}, s.limits.MaxConnections)
	for {
		conn, err := listener.Accept()
		if errors.Is(err, net.ErrClosed) {
			return
		}
		if err != nil {
			// Out of file handles, most likely: asking again at once would only spin.
			fmt.Fprintf(os.Stderr, "stream-server: accept failed: %v\n", err)
			time.Sleep(100 * time.Millisecond)
			continue
		}
		if peer, ok := conn.RemoteAddr().(*net.TCPAddr); !ok || !peer.IP.IsLoopback() {
			conn.Close()
			continue
		}
		permits <- struct{}{}
		go func() {
			defer func() { <-permits }()
			defer conn.Close()
			if err := s.handle(conn); err != nil {
				fmt.Fprintf(os.Stderr, "stream-server: connection ended with an error: %v\n", err)
			}
		}()
	}
}

type requestHead struct {
	method, path string
	headers      map[string]string
}

func asciiLower(s string) string {
	b := []byte(s)
	for i, c := range b {
		if c >= 'A' && c <= 'Z' {
			b[i] = c + 'a' - 'A'
		}
	}
	return string(b)
}

// parseHead parses everything before the blank line. Duplicate headers keep the first value, except that a
// duplicate Host, Origin or Range makes the request invalid.
func parseHead(text string) (requestHead, bool) {
	lines := strings.Split(text, "\r\n")
	first := strings.Split(lines[0], " ")
	if len(first) != 3 || !strings.HasPrefix(first[2], "HTTP/1.") {
		return requestHead{}, false
	}
	head := requestHead{method: first[0], path: first[1], headers: map[string]string{}}
	for _, line := range lines[1:] {
		if line == "" {
			continue
		}
		name, value, found := strings.Cut(line, ":")
		name = asciiLower(strings.TrimSpace(name))
		if !found || name == "" || strings.Contains(name, " ") {
			return requestHead{}, false
		}
		if _, dup := head.headers[name]; dup {
			if name == "host" || name == "origin" || name == "range" {
				return requestHead{}, false
			}
			continue
		}
		head.headers[name] = strings.TrimSpace(value)
	}
	return head, true
}

type rangeKind int

const (
	rangeFull rangeKind = iota
	rangePart
	rangeUnsatisfiable
)

// parseNumber reads an unsigned number as the Rust server does, which takes a leading `+`.
func parseNumber(s string) (uint64, bool) {
	if rest, found := strings.CutPrefix(s, "+"); found {
		s = rest
	}
	n, err := strconv.ParseUint(s, 10, 64)
	return n, err == nil
}

// parseRange reads one `bytes=` range against a file of length bytes. Multiple ranges are not served (the
// whole file is).
func parseRange(header string, present bool, length uint64) (kind rangeKind, start, end uint64) {
	spec, found := strings.CutPrefix(strings.TrimSpace(header), "bytes=")
	if !present || !found || strings.Contains(spec, ",") {
		return rangeFull, 0, 0
	}
	a, b, found := strings.Cut(spec, "-")
	a, b = strings.TrimSpace(a), strings.TrimSpace(b)
	if !found || length == 0 {
		return rangeUnsatisfiable, 0, 0
	}
	if a == "" {
		n, ok := parseNumber(b)
		if !ok || n == 0 {
			return rangeUnsatisfiable, 0, 0
		}
		return rangePart, length - min(n, length), length - 1
	}
	start, ok := parseNumber(a)
	if !ok || start >= length {
		return rangeUnsatisfiable, 0, 0
	}
	end = length - 1
	if b != "" {
		e, ok := parseNumber(b)
		if !ok || e < start {
			return rangeUnsatisfiable, 0, 0
		}
		end = min(e, end)
	}
	return rangePart, start, end
}

// check says why a request is refused before any file is touched (status not 0), or the lease it names.
func check(head requestHead, port int) (leaseID string, status int, reason string) {
	if _, ok := head.headers["origin"]; ok {
		return "", 403, "Forbidden"
	}
	if host, ok := head.headers["host"]; !ok || host != "127.0.0.1:"+strconv.Itoa(port) {
		return "", 403, "Forbidden"
	}
	if head.method != "GET" && head.method != "HEAD" {
		return "", 405, "Method Not Allowed"
	}
	id, found := strings.CutPrefix(head.path, "/s/")
	if !found || len(id) != 64 || strings.Trim(id, "0123456789abcdef") != "" {
		return "", 404, "Not Found"
	}
	return id, 0, ""
}

var errHead = errors.New("no request head")

func readHead(r io.Reader, max int) (string, error) {
	var buf []byte
	chunk := make([]byte, 2048)
	for {
		n, err := r.Read(chunk)
		buf = append(buf, chunk[:n]...)
		if end := bytes.Index(buf, []byte("\r\n\r\n")); end >= 0 {
			if !utf8.Valid(buf[:end]) {
				return "", errHead
			}
			return string(buf[:end]), nil
		}
		if err != nil || len(buf) > max {
			return "", errHead
		}
	}
}

type header struct{ name, value string }

func respond(w io.Writer, status int, reason string, extra ...header) error {
	var b strings.Builder
	fmt.Fprintf(&b, "HTTP/1.1 %d %s\r\nConnection: close\r\nCache-Control: no-store\r\nX-Content-Type-Options: nosniff\r\n", status, reason)
	hasLength := false
	for _, h := range extra {
		fmt.Fprintf(&b, "%s: %s\r\n", h.name, h.value)
		hasLength = hasLength || strings.EqualFold(h.name, "content-length")
	}
	if !hasLength {
		b.WriteString("Content-Length: 0\r\n")
	}
	b.WriteString("\r\n")
	_, err := io.WriteString(w, b.String())
	return err
}

func contentType(name string) string {
	lower := asciiLower(name)
	switch lower[strings.LastIndexByte(lower, '.')+1:] {
	case "mkv":
		return "video/x-matroska"
	case "mp4", "m4v":
		return "video/mp4"
	case "webm":
		return "video/webm"
	case "avi":
		return "video/x-msvideo"
	case "ts":
		return "video/mp2t"
	case "mov":
		return "video/quicktime"
	}
	return "application/octet-stream"
}

func (s *state) handle(conn net.Conn) error {
	if err := conn.SetReadDeadline(time.Now().Add(s.limits.HeadTimeout)); err != nil {
		return err
	}
	text, err := readHead(conn, s.limits.MaxHeadBytes)
	if err != nil {
		return nil
	}
	head, ok := parseHead(text)
	if !ok {
		return respond(conn, 400, "Bad Request")
	}
	id, status, reason := check(head, s.port)
	if status != 0 {
		return respond(conn, status, reason)
	}
	entry, ok := s.lease(id)
	if !ok {
		return respond(conn, 404, "Not Found")
	}
	length := entry.length
	rangeHeader, present := head.headers["range"]
	kind, start, end := parseRange(rangeHeader, present, length)
	status, reason = 206, "Partial Content"
	switch kind {
	case rangeUnsatisfiable:
		return respond(conn, 416, "Range Not Satisfiable", header{"Content-Range", fmt.Sprintf("bytes */%d", length)})
	case rangeFull:
		status, reason, start, end = 200, "OK", 0, max(length, 1)-1
	}
	var count uint64
	if length != 0 {
		count = end - start + 1
	}
	headers := []header{
		{"Content-Type", contentType(entry.fileName)},
		{"Accept-Ranges", "bytes"},
		{"Content-Length", strconv.FormatUint(count, 10)},
	}
	if status == 206 {
		headers = append(headers, header{"Content-Range", fmt.Sprintf("bytes %d-%d/%d", start, end, length)})
	}
	if err := respond(conn, status, reason, headers...); err != nil {
		return err
	}
	if head.method == "HEAD" || count == 0 {
		return nil
	}

	// A player that seeks drops its connection. The read head waiting for pieces for it must go at once, or it
	// keeps asking the swarm for them; a write would not notice while no data is there.
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	if err := conn.SetReadDeadline(time.Time{}); err != nil {
		return err
	}
	go func() {
		// Ends when the connection does; how it ended does not matter.
		_, _ = io.Copy(io.Discard, conn)
		cancel()
	}()

	reader, err := entry.torrent.reader(ctx, entry.fileID)
	if err != nil {
		return err
	}
	defer reader.Close()
	if _, err := reader.Seek(int64(start), io.SeekStart); err != nil {
		return err
	}
	// The wrapper hides TCPConn.ReadFrom, which would copy through its own small buffer.
	_, err = io.CopyBuffer(struct{ io.Writer }{conn}, io.LimitReader(reader, int64(count)), make([]byte, streamCopyBufBytes))
	if errors.Is(err, context.Canceled) {
		return nil
	}
	return err
}

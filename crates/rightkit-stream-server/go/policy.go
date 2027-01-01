package streamserver

// The tracker address policy. It is a port of `tracker_endpoint` and `public_trackers` in
// crates/rightkit-stream-server/src/server.rs, and of the parts of rightkit-http's strict public-web
// policy those two use (netpolicy.rs: classify_ip, embedded_v4s, hard_block; urlguard.rs:
// strict_denied_ranges). A change on one side belongs on the other.

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"net"
	"net/netip"
	"strconv"
	"strings"
	"sync"
	"time"
	"unicode"
)

const maxTrackerBytes = 512

// lookupFunc resolves a tracker host name.
type lookupFunc func(ctx context.Context, host string) ([]netip.Addr, error)

func systemLookup(ctx context.Context, host string) ([]netip.Addr, error) {
	ctx, cancel := context.WithTimeout(ctx, 10*time.Second)
	defer cancel()
	return net.DefaultResolver.LookupNetIP(ctx, "ip", host)
}

// cleanTrackers takes tracker URLs as add-ons give them (`tracker:udp://...` is Stremio's form) and drops
// `dht:` hints and anything that is not udp, http or https.
func cleanTrackers(raw []json.RawMessage, max int) []string {
	var out []string
	for _, item := range raw {
		if len(out) >= max {
			break
		}
		var t string
		if len(item) == 0 || item[0] != '"' || json.Unmarshal(item, &t) != nil {
			continue
		}
		t = strings.TrimPrefix(t, "tracker:")
		if len(t) > maxTrackerBytes || strings.IndexFunc(t, func(r rune) bool { return unicode.IsControl(r) || unicode.IsSpace(r) }) >= 0 {
			continue
		}
		if strings.HasPrefix(t, "udp://") || strings.HasPrefix(t, "http://") || strings.HasPrefix(t, "https://") {
			out = append(out, t)
		}
	}
	return out
}

// trackerEndpoint is the host and port a tracker URL names. It refuses anything that is not a plain udp://
// tracker on a public-web host. HTTP(S) trackers are refused: their client follows redirects and takes no
// address policy. The authority is limited to ASCII names, dotted quads and bracketed IPv6, so the torrent
// library's URL reader and this one name the same host, and no user info is carried.
func trackerEndpoint(tracker string) (host string, port uint16, ok bool) {
	rest, found := strings.CutPrefix(tracker, "udp://")
	if !found || strings.Contains(tracker, `\`) {
		return "", 0, false
	}
	authority := rest
	if i := strings.IndexAny(rest, "/?#"); i >= 0 {
		authority = rest[:i]
	}
	for i := 0; i < len(authority); i++ {
		c := authority[i]
		if !(c >= 'a' && c <= 'z' || c >= 'A' && c <= 'Z' || c >= '0' && c <= '9' || strings.IndexByte(".-_:[]", c) >= 0) {
			return "", 0, false
		}
	}
	// The port is always written; a bracketed IPv6 host without one ends in `]`.
	colon := strings.LastIndexByte(authority, ':')
	if colon < 0 {
		return "", 0, false
	}
	n, err := strconv.ParseUint(authority[colon+1:], 10, 16)
	if err != nil || n == 0 {
		return "", 0, false
	}
	written := authority[:colon]
	if strings.HasPrefix(written, "[") {
		inner, closed := strings.CutSuffix(written[1:], "]")
		if !closed {
			return "", 0, false
		}
		ip, err := netip.ParseAddr(inner)
		if err != nil || !ip.Is6() || ip.Is4In6() || !publicIP(ip) {
			return "", 0, false
		}
		return ip.String(), uint16(n), true
	}
	if written == "" || strings.ContainsAny(written, "[]:") {
		return "", 0, false
	}
	host = strings.TrimRight(strings.ToLower(written), ".")
	if host == "" || host == "localhost" || strings.HasSuffix(host, ".localhost") || isMetadataHost(host) {
		return "", 0, false
	}
	if ip, numeric := parseLegacyIPv4(host); numeric {
		// `127.1`, `0x7f.0.0.1`, `2130706433`: resolvers disagree on these, so only the dotted quad passes.
		if written != ip.String() || !publicIP(ip) {
			return "", 0, false
		}
	}
	return host, uint16(n), true
}

func isMetadataHost(host string) bool {
	switch host {
	case "metadata", "metadata.google.internal", "metadata.goog", "instance-data":
		return true
	}
	return strings.HasSuffix(host, ".metadata.google.internal")
}

// parseLegacyIPv4 reads a host the way inet_aton does: one to four parts, decimal, octal or hex.
func parseLegacyIPv4(host string) (netip.Addr, bool) {
	parts := strings.Split(host, ".")
	if len(parts) > 4 {
		return netip.Addr{}, false
	}
	var values []uint64
	for _, p := range parts {
		base := 10
		switch {
		case strings.HasPrefix(p, "0x"):
			base, p = 16, p[2:]
			if p == "" {
				p = "0"
			}
		case len(p) > 1 && p[0] == '0':
			base, p = 8, p[1:]
		}
		v, err := strconv.ParseUint(p, base, 32)
		if err != nil {
			return netip.Addr{}, false
		}
		values = append(values, v)
	}
	last := len(values) - 1
	var addr uint64
	for i, v := range values[:last] {
		if v > 255 {
			return netip.Addr{}, false
		}
		addr |= v << (24 - 8*i)
	}
	if values[last] >= 1<<(32-8*last) {
		return netip.Addr{}, false
	}
	var b [4]byte
	binary.BigEndian.PutUint32(b[:], uint32(addr|values[last]))
	return netip.AddrFrom4(b), true
}

// publicIP says whether the strict public-web policy admits an address.
func publicIP(ip netip.Addr) bool {
	if !ip.IsValid() || ip.Zone() != "" {
		return false
	}
	if ip.Is4() {
		return publicV4(ip.As4())
	}
	b := ip.As16()
	var s [8]uint16
	for i := range s {
		s[i] = binary.BigEndian.Uint16(b[2*i:])
	}
	if ip.IsLoopback() || ip.IsUnspecified() {
		return false
	}
	// All of 64:ff9b::/32 (NAT64, local-use included) and 2002::/16 (6to4), whatever they embed.
	if (s[0] == 0x64 && s[1] == 0xff9b) || s[0] == 0x2002 {
		return false
	}
	// IPv4-mapped and IPv4-compatible forms are as public as the IPv4 address inside.
	if ip.Is4In6() || (s[0]|s[1]|s[2]|s[3]|s[4]|s[5]) == 0 {
		return publicV4([4]byte(b[12:16]))
	}
	switch {
	case b[0] == 0xff: // multicast
		return false
	case s[0]&0xffc0 == 0xfe80: // link-local
		return false
	case s[0]&0xfe00 == 0xfc00 || s[0]&0xffc0 == 0xfec0: // unique-local (holds fd00:ec2::/32), site-local
		return false
	case s[0] == 0x2001 && (s[1] == 0x0db8 || s[1] == 0): // documentation, Teredo
		return false
	}
	return true
}

func publicV4(o [4]byte) bool {
	a, b, c := o[0], o[1], o[2]
	switch {
	case a == 127 || a == 0 || a == 10:
		return false
	case a == 169 && b == 254:
		return false
	case a == 172 && b >= 16 && b <= 31, a == 192 && b == 168, a == 100 && b >= 64 && b <= 127:
		return false
	case a >= 224: // multicast and reserved
		return false
	case a == 192 && b == 0 && (c == 0 || c == 2), a == 198 && (b == 18 || b == 19), a == 198 && b == 51 && c == 100, a == 203 && b == 0 && c == 113:
		return false
	case o == [4]byte{168, 63, 129, 16}: // Azure's wire server, a metadata address in a public range
		return false
	}
	return true
}

func hostAdmitted(ctx context.Context, host string, lookup lookupFunc) bool {
	if ip, err := netip.ParseAddr(host); err == nil {
		return publicIP(ip)
	}
	ips, err := lookup(ctx, host)
	if err != nil || len(ips) == 0 {
		return false
	}
	for _, ip := range ips {
		if !publicIP(ip) {
			return false
		}
	}
	return true
}

// publicTrackers keeps the trackers whose every address is public, in their original order. Names are looked
// up concurrently; a tracker that does not resolve is dropped.
func publicTrackers(ctx context.Context, trackers []string, lookup lookupFunc) []string {
	keep := make([]bool, len(trackers))
	var wg sync.WaitGroup
	for i, t := range trackers {
		host, _, ok := trackerEndpoint(t)
		if !ok {
			continue
		}
		wg.Add(1)
		go func(i int, host string) {
			defer wg.Done()
			keep[i] = hostAdmitted(ctx, host, lookup)
		}(i, host)
	}
	wg.Wait()
	var out []string
	for i, t := range trackers {
		if keep[i] {
			out = append(out, t)
		}
	}
	return out
}

var errNotPublic = errors.New("tracker address is not public")

// publicOnlyConn is the socket the torrent library's UDP tracker client sends on. The library resolves a
// tracker name again for every send, so the address that is really used is checked here, not only at `open`.
type publicOnlyConn struct{ net.PacketConn }

func (c publicOnlyConn) WriteTo(p []byte, addr net.Addr) (int, error) {
	udp, ok := addr.(*net.UDPAddr)
	if !ok || udp.Zone != "" {
		return 0, errNotPublic
	}
	ip, ok := netip.AddrFromSlice(udp.IP)
	if !ok || !publicIP(ip) {
		return 0, errNotPublic
	}
	return c.PacketConn.WriteTo(p, addr)
}

func listenPublicOnly(network, addr string) (net.PacketConn, error) {
	conn, err := net.ListenPacket(network, addr)
	if err != nil {
		return nil, err
	}
	return publicOnlyConn{conn}, nil
}

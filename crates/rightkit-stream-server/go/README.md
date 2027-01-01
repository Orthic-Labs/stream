# stream-server (Go)

The stream-server sidecar of `crates/rightkit-stream-server`, written over
[anacrolix/torrent](https://github.com/anacrolix/torrent) v1.66.2, unmodified (MPL-2.0).
It takes the place of the whole Rust sidecar program: same command line, same JSON lines, same
loopback HTTP. The Rust supervisor (`client.rs`) and the application do not change.

A whole program, not a Go engine behind the Rust server: the supervisor already speaks to the
sidecar only over that protocol, and an engine behind the Rust server would add a second process
and a second internal interface to secure. The cost is that the tracker address policy exists
twice (`policy.go` here, `rightkit-http` in Rust).

Status: a candidate beside librqbit, which stays until the two are measured.

## Building

An application builds its sidecar from its own thin `main` (as `cmd/stream-server` does):

    CGO_ENABLED=0 go build -trimpath -o <binaries>/stream-server-<triple> ./cmd/stream-server

`CGO_ENABLED=0` is required: it selects the pure Go uTP transport and leaves out libutp and
SQLite. Shipping it needs an anacrolix/torrent MPL-2.0 entry in the third-party notices.

## Differences from the librqbit sidecar

- Every datagram to a tracker is checked against the address policy, not only the name at `open`.
- A player that closes (or half-closes) its connection ends the read waiting for it at once.
- The files of one torrent are kept under `<cache-dir>/<info hash>/`.
- A torrent whose file paths the library refuses fails as `open_timeout`, not `open_failed`.

## Measuring

    node measure/compare.mjs --rust <librqbit stream-server> --go <go stream-server>

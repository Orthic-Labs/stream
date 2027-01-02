# Stream server sidecar (SRV-001..011)

`stream-server --cache-dir <dir>`; JSON lines on stdin/stdout: ready `{ready, port}`, `open`, `revoke`, `shutdown`; exits
on EOF. HTTP on 127.0.0.1: only `GET`/`HEAD /s/<lease>`; any `Origin` or foreign `Host` refused; 256-bit lease.
Only public `udp://` trackers. `no_space` refusal. Started on first torrent, stopped after 10 idle minutes; direct links
never use it. Peer-to-peer only after consent.

Testable without a torrent session: start/stop, HTTP refusals, malformed `open`, `revoke`, unknown command. A valid `open`
creates the session (all-interface listener, DHT), so everything behind it is held. Cache bound unsettled (SRV-009).

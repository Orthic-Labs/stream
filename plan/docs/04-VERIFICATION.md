# 04 — Verification: matrix, tests and gates

> **Revision 3.** Sections 1 to 5 are revision 2 and stand, with three changes. S01 cannot be run from a console, because DevTools are denied in every build: use the hosted test page of file 02, M0a step 8. "Controlled local pages and fixtures" means pages you host and your own real files; the app carries no mocks or seeded data, and hostile-input cases (S04, S08 to S10) are proved in the RightKit crates that own them. Section 2's functional tests are run as the journeys of section 7 or as owner-observed rows. Sections 6 and 7 are new.

Every status in this file is **not run**. Fill it from real machines and real accounts. A site that loads is not a pass. A normal browser is the control, not a substitute.

Adapted from pack C's verification matrix, which was the strongest part of the source material, with the corrections from file 00.

## 1. M0 service matrix

One row per service per OS. Statuses: `qualified`, `partial`, `blocked_drm`, `blocked_auth`, `blocked_region`, `blocked_other`, `untested`.

### Windows 11 (WebView2)

| Service | Sign-in | Plays 20 min | Max resolution (hub / Edge) | Fullscreen | Subtitles | Stops on switch | Survives restart | Status |
|---|---|---|---|---|---|---|---|---|
| Netflix | | | | | | | | untested |
| Prime Video | | | | | | | | untested |
| JioHotstar | | | | | | | | untested |
| Apple TV | | | | | | | | untested |
| YouTube, signed out | n/a | | | | | | n/a | untested |
| YouTube, Google sign-in | | | | | | | | untested |
| SoundCloud | | | n/a | n/a | n/a | keeps playing | | untested |

### macOS 14+ (WKWebView)

| Service | Sign-in | Plays 20 min | Max resolution (hub / Safari) | Fullscreen | Subtitles | Stops on switch | Survives restart | UA override needed | Status |
|---|---|---|---|---|---|---|---|---|---|
| Netflix | | | | | | | | | untested |
| Prime Video | | | | | | | | | untested |
| JioHotstar | | | | | | | | | untested |
| Apple TV | | | | | | | | | untested |
| YouTube, signed out | n/a | | | | | | n/a | | untested |
| YouTube, Google sign-in | | | | | | | | | untested |
| SoundCloud | | | n/a | n/a | n/a | keeps playing | | | untested |

How to fill it:

- Use a real subscription title, not a trailer. For JioHotstar test from an eligible region; otherwise the result is `blocked_region`.
- Record the environment once per machine: OS build, WebView2 runtime or Safari/WebKit version, GPU, display and whether it is HDCP-capable, app commit.
- Note the sign-in method (password, passkey, MFA, popup).
- Never record passwords, cookies or screenshots of protected video.
- "Stops on switch" means you listened: open another service while this one is playing and confirm silence within a second. For SoundCloud, test both going Home (should keep playing) and opening Netflix (should go silent).
- Save one file per cell group from `templates/compatibility-result.json` to `docs/compatibility/<platform>-<service>.json`. Redo affected rows after OS or web view updates.

## 2. Functional tests

| ID | From | Scenario | Pass when |
|---|---|---|---|
| F01 | M1 | Cold launch | Only the shell exists: no service view, no mpv, no server |
| F02 | M1 | Switch services 100 times | Right profile and page each time; no duplicate view; handles flat |
| F03 | M1 | Destroy and recreate a view | Still signed in; other services unaffected |
| F04 | M1 | Reset one profile | Only that service is signed out, after confirmation |
| F05 | M1 | Leave a playing video service | Audio stops within a second, or the view is closed |
| F06 | M0 | Background audio | Plays on Home; silent within a second of another service opening; never two audible services |
| F07 | M1 | Sign-in popup, MFA, passkey | Completes in the service's own flow; popup closes |
| F08 | M1 | Service marked external | Opens in the browser; UI says so; nothing pretends to control it |
| F09 | M1 | Service web view crashes | Shell survives; view can be reopened; profile intact |
| F10 | M1 | Two clicks at once; click during eviction | One view, correct final state |
| F11 | M1 | Resize, DPI change, second monitor, fullscreen | Service view stays aligned to the content rectangle; focus returns to the shell |
| F12 | M1 | Sleep and wake | Recovers or fails visibly; no stuck audio |
| F13 | M2 | One add-on fails or is slow | Other catalogs still show; failure is labelled |
| F14 | M2 | Type fast in search | Old results never overwrite new ones; request count bounded |
| F15 | M2 | Same title from two add-ons | Merged only on matching id and type |
| F16 | M3 | Local and HTTP playback | Tracks, subtitles, seek, pause, speed, fullscreen, resume |
| F17 | M3 | 50 start/stop cycles | No orphan mpv process |
| F18 | M3 | No hardware decode available | Software fallback or clear error; diagnostics show what was used |
| F19 | M3 | Source disconnects or URL expires | Bounded retry, clear failure, clean-up |
| F20 | M3 | Forced quit during playback | Database valid; resumes from last checkpoint |
| F21 | M3 | Media keys | Control mpv; no claim to control service views or the external browser |
| F22 | M4 | Torrent-backed stream: range and seek | Correct bytes; stopping cancels the transfer; cache under its cap |
| F23 | M4 | Stremio library offline, then online | Local progress kept; sync follows upstream's conflict rule |
| F24 | M5 | Unified search | One query shows Stremio results and service chips; chips open the right service search |
| F25 | M6 | Install on a clean machine | Runs with no developer tools present |
| F26 | all | Keyboard and screen reader | Visible focus, labelled controls, rail usable without a mouse, reduced motion respected |
| F27 | M0 | Click quickly through every service | Afterwards: 1 visible, at most `maxWarm` warm, at most 1 background audio; the process list agrees |
| F28 | M0 | An open fails (network blocked) | The previous service is still showing and playing; the error appears on the failed service's card |
| F29 | M0 | "Open in browser" on a playing service | Browser opens the page; the embedded copy is gone, not playing |
| F30 | M0 | Close a service with a sign-in popup open | The popup closes too |
| F31 | M1 | Nothing loaded for five minutes | No periodic wakeups from the app; CPU at the idle budget |
| F32 | M1 | A close is made to fail (test hook) | State still shows the view; the card shows the error; it is retried; nothing is reported as released until it is |
| F33 | M3 | Kill the mpv helper during playback | Shell stays up, reports the failure, can play again |
| F34 | M3 | Start native playback while a service plays, and the reverse | The other engine is stopped first; never two audible |

## 3. Security tests (all must pass before daily use)

Use controlled local pages and fixtures for attacks. Never test against a real service.

| ID | From | Attack or input | Pass when |
|---|---|---|---|
| S01 | M0 | In a service view's console: `window.__TAURI_INTERNALS__.invoke('list_services')` | Rejected. Repeat from a sign-in popup. Test with the release capability file, not a debug variant |
| S02 | M1 | Try to navigate the shell page to a remote URL | Blocked |
| S03 | M1 | Service redirects or opens a popup to an off-list host (enforce mode) | Blocked and listed; never gains a local URL or IPC |
| S04 | M1 | Look-alike host (`netflix.com.evil.example`, `evilnetflix.com`) | Not treated as allowed (unit-tested in the starter) |
| S05 | M1 | Two services, one controlled test origin | Cookies set in one profile are invisible in the other |
| S06 | M1 | Service page requests download, camera, file access | Denied by default |
| S07 | M1 | Credentials or tokens in logs and stored URLs | Redacted; none present |
| S08 | M2 | Add-on URL with `file://`, loopback, link-local, private range, cloud metadata address | Rejected unless explicitly approved as a local add-on |
| S09 | M2 | Add-on redirects to a private address; DNS rebinding | Every hop and resolved address revalidated |
| S10 | M2 | Oversized or malformed manifest, image, subtitle | Bounded time and memory; clean rejection |
| S11 | M3 | UI sends an arbitrary mpv option, script or command | No such command exists; typed set only |
| S12 | M3 | Crafted media crashes the player | Shell stays up; player reported as failed |
| S13 | M3 | Path traversal or symlink out of a granted folder | Cannot read outside the grant |
| S14 | M4 | Connect to the streaming server from another machine | Refused; nothing listens off loopback |
| S14b | M4 | From a page inside a service view (use a controlled test origin): `fetch`, `<video src>` and `<img src>` against the server's address, with and without a guessed path | Every request refused: wrong or missing session secret, or a web `Origin`. Loopback binding alone would not pass this |
| S14c | M3 | Another local process connects to the mpv control channel | Refused by pipe or socket permissions; no TCP port exists |
| S15 | M6 | Tampered binary or update manifest | Verification fails; nothing runs |
| S16 | M6 | Licence audit | Notices present; shipped mpv build flags match the claimed licence; no GPL code copied |

## 4. Native player fixtures

Use files you made or public-domain/openly licensed test media. Keep a checksum and the expected codec, resolution, frame rate and duration for each.

- 1080p H.264 + AAC in MP4
- HEVC Main10 in MKV with several audio and subtitle tracks
- AV1 and VP9 where the hardware supports them
- 4K HDR10 (check on an HDR display)
- DTS or TrueHD audio; SRT, ASS and PGS subtitles
- Variable frame rate; a file longer than two hours
- HLS and DASH from a server you control
- MP3, FLAC, Opus, WAV
- A truncated file and a corrupted file
- A slow and an interrupted network source

For each: observed decoder (`hwdec-current`), dropped frames, A/V sync, seek delay, memory, CPU. Record combinations you could not test (no HDR display, no receiver) as untested rather than supported.

## 5. Performance protocol

- Reference machines measured on `0.1.9` (`3347765`), `0.1.15` (`f62ee7c` 10-min soak), and `0.1.16` (`ee9dd5d` strict `all_ok=true` hidden muted `stream-dev` runs with `rightkit-control 0.6.16 multiwebview`, 2026-12-27/28):
  - **Windows:** 13th Gen Intel Core i9-13900H, 63.7 GB RAM, Intel Iris Xe Graphics (`32.0.101.7088`) + NVIDIA GeForce RTX 4070 Laptop GPU (`32.0.16.2147`), Windows 11 Pro `10.0.26300`, WebView2 `159.0.4402.78`.
  - **macOS:** Apple M6, 24.0 GB unified RAM, macOS `27.0.1 (26A434)`, Safari / WKWebView `27.0.1`.
- Measure the whole process tree: Rust process, every web view process, mpv, streaming server. On Windows: private bytes and working set, CPU and GPU engine use. On macOS: `footprint --noCategories`, `ps`, `top`, `ioreg`.
- Same display, power mode, network, title, quality and cache state for each comparison. At least 10 runs, 20 for a p95. Report the sample count.
- Compare a service in the hub with the same title in one browser tab. Compare mpv in the hub with standalone mpv of the same build.

| Metric | Target | Windows (`0.1.9` / `0.1.16`) | macOS (`0.1.9` / `0.1.16`) |
|---|---|---|---|
| Cold launch to interactive, p95 | 2 s or less | `0.1.16` hidden `stream-dev` `wait [data-testid="provider-appletv"]` = **887.8 ms** (real profile; `LIVE_NAMESPACES settings=stream legal=stream-legal`; `app_launch` journey incl. 1.07 GB snapshot copy `23.31 s`; N=20 excluding snapshot copy not run because `Mode::Release` refuses `--suite-root`) | `0.1.15` hidden `stream-dev` `N=20` full `qa open + wait + qa close` = `p50 12.24 s / p95 13.07 s` (dominated by `qa open` snapshot/poll; `wait [data-testid="home"]` itself measured `393 ms`); `0.1.16` `LIVE_NAMESPACES settings=stream legal=stream-legal` |
| Cold-open 5 services (`all_ok=true`, hidden muted) | No blank stall / unblocked | **PASS** (`0.1.16`, `hide_until_loaded: false`, full-size `1180x708` D3D surface): `appletv` `39 ms` click / `3,011 ms` load, `hotstar` `49 ms` / `3,465 ms`, `prime` `56 ms` / `2,634 ms`, `youtube-music` `46 ms` / `3,481 ms`, `soundcloud` `38 ms` / `9,929 ms`; `blocked` absent on all 5 | **PASS** (`0.1.16`): `appletv` `93 ms` click / `358 ms` load, `hotstar` `133 ms` / `1,861 ms`, `prime` `94 ms` / `1,852 ms`, `youtube-music` `109 ms` / `1,929 ms`, `soundcloud` `198 ms` / `922 ms`; `blocked` absent on all 5 |
| Engine CLI RPC latency (N=20, p50 / p95) | Reference | `33.96–90.39 ms` p50 / `39.59–100.62 ms` p95 | `4.53–5.31 ms` p50 / `5.15–5.84 ms` p95 |
| Idle whole tree, no service open | 180 MiB or less; investigate above 250 MiB | **538.1–563.4 MB WS / 622.1–785.0 MB priv** (9 procs, 3,845 handles; investigated: Rust app+engine = `54.9 MB` WS; WebView2 Chromium baseline 6 procs = `476.4 MB` WS incl. `gpu-process` `152.2 MB` WS) | **148.8 MB `phys_footprint`** whole tree (5 procs incl. `WebContent` 86 MB, `WebKit.GPU` 15 MB, `Networking` 6.8 MB; `0.1.16` Rust root `94` FDs) — **PASS** |
| Idle CPU, 60 s median | 1% of one core or less | **0.0%** of one core (11×5 s intervals; 9/11 at `0%`) — **PASS** | **0.0%** across all 5 processes (6×10 s intervals) — **PASS** |
| Switch to a warm service, p95 | 300 ms or less | **PASS** (`0.1.16`, `all_ok=true`, `N=50` across Apple TV / JioHotstar / Prime): `min 23.0 ms`, **`p50 36.4 ms`**, **`p95 77.8 ms`**, `p99 95.6 ms`, `max 95.6 ms` | **PASS** (`0.1.16`, `all_ok=true`, `N=50` across Apple TV / JioHotstar / Prime): `min 29.5 ms`, **`p50 61.0 ms`**, **`p95 79.4 ms`**, `p99 84.2 ms`, `max 84.2 ms` |
| F02 50-cycle switch leak soak | ~0 MB / ~0 handle slope, 0 orphans | **PASS** (`0.1.16`, `all_ok=true`, 40 procs across 5 loaded services): `ws_slope = -176.8 MB` per 5-cycle bucket (`3,438.7 -> 2,232.2 MB` WS as `TrySuspend` froze idle views; post-warmup cycles 15–50 priv `3,659.2 -> 3,527.1 MB`, handles `20,646 -> 20,234`), `0` errors, `0` Crashpad delta, `0` orphans | **PASS** (`0.1.16`, `all_ok=true`, `94` root FDs, `0` errors, `0` orphans; `0.1.15` Rust tree 3 procs: `footprint_slope = +0.097 MB`, `fd_slope = 0.000`, WebKit XPC runs under `launchd` `ppid=1`) |
| 10-minute parked/frozen soak (`#40`) | Low CPU, ~0 MB/min drift, instant wake | **PASS** (`0.1.16` 60 s settle across 5 warm services dropped WS `2,165.7 -> 670.0 MB` (`-1,495.7 MB`) and priv `3,575.8 -> 3,251.4 MB` (`-324.4 MB`), `60 s` wake **`76.8 ms`**, `verified: true` restore; `0.1.15` 10-min parked soak: `+0.023 MB/min` priv, `0.10%` median CPU) | **PASS** (`0.1.15`, Rust tree `stream-dev` + `engine`, 3 parked views): 10-min slopes **`-0.273 MB/min`** (`47.2 -> 42.2 MB`), `fd_slope = -0.055/min` (`109 -> 108` FDs), `0.50–0.80%` CPU, `t=10m` resume **`44.6 ms`**, `verified: true` restore |
| One service playing vs one browser tab | About equal | not run (requires signed-in owner observation) | not run (requires signed-in owner observation) |
| Tree after a service is destroyed | Near idle within 60 s | `0` orphans across all hidden QA runs and soaks; `0.1.16` `TrySuspend` 60 s settle dropped WS `-1,495.7 MB` (`2,165.7 -> 670.0 MB`) and priv `-324.4 MB` | `0` orphans after quit and soaks; closing a `WKWebView` drops its `WebContent` XPC `phys_footprint` from `252 MB` to `0 MB` (process exited) |
| Warm view: memory held vs reload time saved | Sets `warmSeconds` | `maxWarm=6` (WebView2 `TrySuspend` + shared-profile thaw/re-freeze in `rightkit-content-views 0.1.1`; `0.1.16` `p95 77.8 ms` warm switch) | `maxWarm=3` (`0.1.16` `p95 79.4 ms` warm switch; macOS 27.0.1 live `tv.apple.com` probe: `isHidden`+media suspend `252 MB`, `orderOut:` `249 MB`, `_suspendPage:` `247 MB`/`22.2 ms` resume, `interactionState`+`_close` `0 MB` with reload) |
| Native playback vs standalone mpv | 100 MiB or less extra; 5 points of one core or less extra | `watching` J-010 playback + failover **PASS**; F17 50 `mpv` cycles `2.33 s`, `0` orphans; side-by-side hub-vs-standalone delta not run | standalone `mpv` benchmarked; in-process LGPL `libmpv 0.2.0` hub-vs-standalone delta not run |
| Hardware decode on supported files | Confirmed active, no sustained drops | **PASS** — `mpv v0.42.0` zero-copy `d3d11va` -> `VO: [gpu-next] 1920x1080 d3d11[nv12]`; 1080p60 10 s `d3d11va-copy` `2.30 s` CPU / `156.3 MB` WS vs `hwdec=no` `6.97 s` CPU (**3.03×** less CPU) / `175.6 MB` WS | **PASS** — `mpv v0.42.0` `videotoolbox` (H.264/HEVC/VP9/AV1); 1080p60 10 s `videotoolbox-copy` `0.51 s` CPU / `115.4 MiB` peak vs `hwdec=no` `2.16 s` CPU (**4.2×** less CPU) / `151.6 MiB` peak |
| Loaded views after rapid switching | Configured `maxWarm` + single active playback | `switching` J-005 + `0.1.16` strict `all_ok=true` 50-cycle `F02` **PASS** (`0` foreground steals; strict single-playback enforced across all 7 services) | `0.1.16` strict `all_ok=true` 50-cycle `F02` **PASS** (`p95 79.4 ms`, `0` orphans; strict single-playback enforced) |
| Wakeups with nothing loaded | None from the app | Idle eviction & memory-watch loops park on `tokio::sync::Notify` (`0%` 60 s median CPU); `Trailer.tsx` 4 Hz timeout interval leak & `player.rs` unbounded `files` map plugged | Idle loops park on `Notify`; `0.0%` CPU across 60 s (`1` idlew); `Trailer.tsx` & `player.rs` leaks plugged |
| Battery over a matched 30-minute session, hub vs browser | No worse | not run (owner-observed) | not run (owner-observed) |
| GPU video-decode use while playing, hub vs browser / mpv | About equal | Bundled `mpv` PDH `engtype_VideoDecode` `11.5–24.1%` (vs `0.0%` idle), `nvidia-smi` decoder `13–24%` at `P8` `7.25–7.48 W` (vs `P8` `5.02 W` idle); browser comparison not run | Apple M6 VideoToolbox confirmed active (`4.2×` CPU reduction); browser comparison not run |
| Behaviour under memory pressure | Warm views released first; playback continues | `rightkit-sysmem 0.1.1` `is_memory_low()` + `Hub::release_oldest` wired & unit-tested; live synthetic pressure injection not run | `rightkit-sysmem 0.1.1` `is_memory_low()` + `Hub::release_oldest` wired & unit-tested; live synthetic pressure injection not run |
| Temperature and fan over a two-hour session | No worse than the browser | not run (owner-observed) | not run (owner-observed) |

These are budgets. Missing one means investigate and write down why, not hide a process from the measurement.

## 6. Gate order under RightKit

1. **M−1 prerequisites** (file 02 section 3, file 05 section 9). Record the selected commit, lock hashes, the installed gate and broker, the platform and the approval.
2. **Class A first**, through `rightkit-gate --to check`, green on the exact commit before anything compiles. Mac and Dell compile through the broker. No bare `cargo`, no `tauri dev` or `tauri build`.
3. **Package** through `rightkit-gate --to package --platform mac|win`. The gate ends there. Install the exact sealed package.
4. **Installed qualification outside the gate**: `right-release qa --stage installed`, with snapshot and restore, the receipt bound to the package SHA-256, the journey-list SHA-256 and the session. Then the owner-observed rows: the DRM matrix of section 1, the functional and security tests for the milestone, and the measurements of section 5. Real protected playback needs your sign-in; a pass is never simulated.
5. **Release** separately: build-free upload, explicit tier, the ratified provider, no changed bytes after QA. A missing required journey, receipt or signature blocks it.

A milestone is not finished while one of its tests is unrun, unless you have written down that you accept the gap.

## 7. RightKit journeys

Planned, not run. They add to sections 1 to 5; they do not replace them. A journey runs on the installed package on a separate test profile with made-up data and disposable accounts, never the live profile (OD-54); real data only when the owner asks for that run, with a verified restore. Rows that need your eyes, ears or accounts stay owner-observed (file 02).

| ID | Milestone | Journey | Evidence |
|---|---|---|---|
| RK01 | M−1 | Every enforced desktop row has an exact published pin and a production call site | Ownership report, `right-release doctor`, no unratified N/A |
| RK02 | M−1 | First run: legal gate, receipt, settings, licence status reported as disabled, not shown again on relaunch | The template's J-002 and J-003 on the hub |
| RK03 | M0 | A content view and a popup it opens cannot call any command | The hosted test page prints a rejection; `ContentWebviewSpec::validate` refuses a granting capability |
| RK04 | M1 | Lifecycle and caps: open, switch among three, rapid pass through all, return Home | State right after every step; never more than one visible, one warm, one background; process list agrees |
| RK05 | M1 | Who may play: delayed stop, stale generation, failed open | Previous owner confirmed silent before a new grant; timeout fails closed; a failed open leaves the previous service showing |
| RK06 | M1 | Overlay, shortcuts and focus above a service view; DPI and fullscreen | Palette opens over a live view; no key capture when the window is unfocused |
| RK07 | M1 | Warm expiry, profile reset, settings corruption, store restart | A released view reopens at its stripped URL; resetting one profile leaves another's data; recovery without a second writer |
| RK08 | M1, M5 | M22 CLI from the release artifact with the GUI closed; spoofed discovery record | Same handlers as the window; signature checked before running; window-bound commands answer `GUI_REQUIRED` |
| RK09 | M2 | Browse Cinemeta, open detail, list streams; one add-on failing; superseded search | Partial results shown; a stale result never applied |
| RK10 | M3 | Native playback: 50 start/stop cycles, helper killed mid-play, forced quit | No orphan process; app survives; resume from the last checkpoint; no secret in argv or logs |
| RK11 | M3 | Media keys, Now Playing, sleep and resume | One `Source::Native` registration for mpv; nothing registered for web view playback; paused on suspend |
| RK12 | M4 | Streaming server lease from the player and from a page inside a service view | Wrong secret, wrong `Host`, a web `Origin`, an expired lease and a non-loopback bind all refused; stopping playback ends the transfer and the server |
| RK13 | M6 | Clean install; wrong receipt or hash; package mutated after QA | Admission refused; upload uses unchanged bytes |
| RK14 | M6 | Idle, one service playing, native playback: whole tree | CPU, memory and wakeups against file 01 section 12; engine not resident without work; Windows profile-process cost recorded |
| RK15 | M6 | Presentation ownership and reuse | App holds look and copy only; the shared transport drives `MediaPlayer`, CutRight's preview and mpv; no second player UI |

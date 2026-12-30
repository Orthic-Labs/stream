# Stream handoff (updated 2026-12-27)

Current state for the next chat. Read this first, then `docs/IMPLEMENTATION-CONTRACT.md` (its "Build, CI and release" section holds the build rules) and `docs/design/DESIGN.md` (the UI redesign).

## State

- **Name & migration:** renamed from `playright` to `stream` across crates, binaries, bundle identifier (`com.orthiclabs.stream`), credential/settings namespaces, updater/R2 paths, and data folder (`Orthic Labs/stream`). On first launch, Stream performs a one-time, non-destructive migration from legacy `Orthic Labs/playright` (via `rightkit-roots`), OS credentials (`com.orthiclabs.playright` -> `com.orthiclabs.stream`), and macOS `WKWebsiteDataStore` / `WebsiteData` (`~/Library/WebKit/com.orthiclabs.playright` -> `com.orthiclabs.stream`). Legacy `playright` data is never deleted automatically.
- **Branch:** work lands on `main` through pull requests. Issues `#19`–`#26`, `#40`, and `#1` track the remaining open verification/compatibility work.
- **Plan:** the Unified Media Hub pack R3 in `plan/` (`plan/docs/`, and the pack zip, which also holds the R2 prototype). The old r0.1 plan is archived in `docs/archive/`.
- **Services & playback rule:** Prime Video, JioHotstar, Apple TV, YouTube, YouTube Music, and SoundCloud run embedded on both systems; Netflix is untested. **One thing plays at a time:** switching between any services or Stremio Home stops/pauses the previous source immediately; minimizing the window leaves active playback running. On Windows, up to 6 hidden views stay frozen via `TrySuspend` (~3 MB each); on macOS, hidden `WKWebView`s are capped at `3` (`MAC_MAX_WARM`).
- **Service pages are held to their allow-lists** (`navigationPolicy: enforce`, with per-run `log` override for qualifying new services), denied camera/microphone/notifications/location, and HTML5 video fullscreen hides the title bar edge-to-edge.
- **Player (LGPL `libmpv`):** in-process LGPL `libmpv 0.42.0` (`rightkit-mpv 0.2.0` with feature `libmpv`) renders inside Stream's window on both Windows (`HWND`) and macOS (`NSOpenGLView`). GPL `mpv.exe`, `Helpers/mpv.app`, `scripts/stage-mpv.mjs`, and `src-tauri/mpv.entitlements.plist` are removed.
- **Build:** Go `gate` only (`gate build … --to package`). CI is the `right-git` `ci` lane (`.github/workflows/ci.yml`), dispatched via `workflow_dispatch` (`GC-T25`), never auto-triggered on PRs.
- **Signed builds:** sealed locally on both Windows and macOS (`Stream_0.1.15_*`). Nothing is uploaded or published without explicit owner approval.
- **QA:** the journeys in `journeys.toml` are Go programs in `qa/go` on managed `right-ctl qa` sessions of the unpublished entry `crates/stream-dev` (`rightkit-qa-host`): the real app on the owner's data under snapshot and restore, plus `--qa-engine <folder>`, which runs the engine on a scratch folder for J-001. The journeys have not been run since the port. Shipped `stream` has zero QA dependencies.
- **Design:** built from `docs/design/DESIGN.md`, which also lists where the app differs from the canvas and why (including native video surface overlay limits).

## Layout

| Path | What |
|---|---|
| `src-tauri/src/` | The Tauri shell (`stream`). `lib.rs` wires everything; `startup.rs` exposes the plain startup seam for `stream-dev`; `services_hub.rs` handles service views and lifecycle; `player.rs` + `video_surface.rs` handle in-process LGPL `libmpv`, torrent leases, progress, and consent; `commands.rs` holds typed UI commands; `main_guard.rs` hardens the `main` webview only. |
| `crates/stream-dev` | Unpublished dev QA entry (`stream-dev`) linking `stream` (`rlib`), `stream-engine` + `rightkit-qa-host`; refuses a plain launch outside `right-ctl qa open` (the scratch-folder engine entry aside); never packaged or shipped. |
| `src-tauri/resources/services.json` | The service registry: ids, URLs, allow-lists, background policy (`pause-then-close`), TMDB provider ids. Compiled in. |
| `crates/engine` | The `stream-engine` sidecar. Stremio-core command table: add-ons, catalogues, meta, streams, account, library, progress, history, watchlist, unified search, TMDB. |
| `crates/stream-server` | The `stream-server` sidecar (`rightkit-stream-server` `server` feature). Loopback HTTP with a lease per stream and 2 GB `keep_free_bytes` disk guard. |
| `crates/protocol` | Shared engine protocol types, `stream` data root resolution, and one-time `playright` -> `stream` data & macOS WebKit store migration. |
| `src/` | React UI. `App.tsx` handles routes and nav. `views/` has Home, Discover, Calendar, Search, Library, Addons, Detail, Player, ServiceView, and AppSettings. |
| `scripts/stage-libmpv.mjs` | Stages LGPL `libmpv` + shared FFmpeg 9.1 libraries (`resources` on Windows, `Contents/Frameworks` on macOS). |
| `.github/workflows/ci.yml` | Rendered by `right-git sync` from `.rightgit.json`; never edit by hand. Dispatched by the gate (`workflow_dispatch`, `GC-T25`). |
| `journeys.toml`, `qa/` | QA: the journey list, the journey programs (`qa/go`) and the test add-on (`qa/addon`). |
| `docs/design/` | The UI design as built. |

## Build and check

Everything goes through the gate; direct `cargo` is refused on the Mac and the Dell.

```sh
pnpm install --frozen-lockfile --ignore-scripts
gate preflight . --workspace <id>...
gate build . --workspace <id>...
gate build . --workspace <id>... --to package
```

## Behaviour still to prove

1. **Compatibility matrix (`#22`):** owner visual quality comparison against Edge (Windows) and Safari (macOS), restart sign-in survival, and YouTube Music playback.
2. **Journeys:** run the `qa/go` programs with `qa-journeys` on Windows and macOS (RightKit `docs/RUNNING-JOURNEYS.md`).
3. **Windows idle RAM:** currently ~550 MB against the 180 MB target (macOS passes at 149 MB).

## Commit conventions

- One push per batch, after Class A passes on the commit.
- Every commit cites an issue (`Refs #N`); a commit that changes code or behaviour also names its contract section (`Contract: docs/IMPLEMENTATION-CONTRACT.md#<heading>`).
- No model names in commits or code.

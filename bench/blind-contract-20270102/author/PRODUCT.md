# Stream: canonical product index

Desktop app (Tauri 2, Rust, React) for Windows 11 x64 and Apple-silicon macOS: streaming services as signed-in web pages
in one window, plus a Stremio add-on home with a native mpv player. Not released (README).

Requirement ids refer to `requirements.json`.

## Subsystems
- [product/desktop.md](product/desktop.md): shell, UI, services, player, security, operations
- [product/engine.md](product/engine.md): engine commands, local library, add-ons, account, CLI, privacy
- [product/stream-server.md](product/stream-server.md): torrent sidecar

## How sources were ranked
1. Explicit recorded decisions and current approved design: `docs/design/DESIGN.md` (owner's canvas, 2026-12-25, including
   its "Where the app differs from the canvas" table), `legal/PRIVACY_NOTICE.md` (public commitments), `README.md`.
2. `docs/IMPLEMENTATION-CONTRACT.md` (interfaces of the 2026-12-04 build).
3. `plan/docs/05` and `02` (normative plan, R3), then `01` and `04`, where not superseded. `plan/docs/00` and `03` are history.
4. Crate READMEs and changelogs: the contract of each crate.
5. Source code: evidence of what exists and of the real interface only. Never the source of an expected outcome.

No separate owner-decision log was in the snapshot (`docs/HANDOFF.md`, cited by the README, is absent).

## Decisions that supersede older text
| Older | Current | Source |
|---|---|---|
| Design of 2026-12-08 | Design canvas of 2026-12-25 | DESIGN.md |
| Controls drawn over the video | Beside it | DESIGN deviations |
| Three sources raced | One starts, others stand by | DESIGN deviations |
| In-repo gap crates / `rightkit-playback` mpv backend | Published crates (`rightkit-mpv` etc.) | IC layout |
| R2 command names (`list_catalogs`, ...) | IC command table (`catalogs.home`, ...) | IC |
| `stream-server` from `stremio-native` | librqbit behind the project's own loopback listener | IC layout |
| Six services | Seven (YouTube Music added) | README table |
| Player on macOS embedded | Separate player window | README, plan 02 M3 |

## CURRENT
Everything with status `current` (92). Those with a `hold` are approved but have no safe automated interface.

## PENDING / target
- CLI-003: `GUI_REQUIRED` for window-bound commands with the GUI closed (plan 05 calls the name a proposal).
- Described by the plan but not in the current design: audio and subtitle language per series (DESIGN: "Not built"),
  an indexed local library (out of v1), Linux and store distribution (not being built), licensing (wired, disabled).
- Release-candidate signing lane is held until RightKit ships its scripts (IC).

## UNKNOWN / CONFLICTING (no cases)
| Id | Conflict or gap |
|---|---|
| HUB-002 | Loaded service pages: three (DESIGN) vs one warm for 120 s (plan 01) vs 6 Windows / 3 macOS (plan 04 record; registry says 6) |
| HUB-003 | Background music on Home (plan) vs "leaving a source stops it" (DESIGN) |
| ADD-005 | Approving a local add-on (plan) vs public https only (rightkit-stremio) |
| ACC-006 | Progress reported to the Stremio library (plan 02) vs history not sent to your Stremio account (privacy notice) |
| ACC-005 | `library.list` signed out |
| PRG-005 | Finished or very short positions in continue watching |
| SRV-009 | Cache cap vs free-space floor |
| CAT-012 | Length limit on unified search |
| OPS-003 | macOS 14+ (plan) vs 15+ (README) |
| OPS-004 | PlayRight migration: in code, no approved design |
| OPS-005 | External subtitles: in code, not in the command table |
| WL-004 | Non-https artwork |

## Never built
DRM circumvention, stream extraction from paid services, ad stripping, region spoofing, browser impersonation, a merged
catalogue or watch history scraped from paid services, a general browser, a cloud backend (plan 01 s1).
Note: `services.json` sends a Safari user agent on macOS, which plan 01 s5.3 allows only when a service rejects the default
and the result is recorded.

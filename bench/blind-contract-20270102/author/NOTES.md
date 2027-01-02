# Notes

## Limitations
- Nothing was built or run. Every case is unexecuted; interface details below are read or assumed from source.
- Success output shape and `--input` parsing live in `rightkit-job-queue` (not in the snapshot). Cases assert with
  whitespace-tolerant regex/substrings, not JSON paths, so they do not depend on an envelope.
- Seeded add-on records assume stremio-core's `Descriptor` JSON (`manifest`, `transportUrl`, `flags`) and its manifest
  fields; stremio-core is not in the snapshot. If the shape is wrong the engine fails to open (storage error) without
  touching the network. The file name `installed_addons.json` is confirmed in source.
- `stream-dev --qa-engine` calls `stream_protocol::init()` (`rightkit_roots::mode`), whose source is not present; I could not
  confirm from source that it reads nothing outside the scrubbed profile. Everything after it uses the scratch folder and
  no credential store. Check this before the first run.
- Several cases rely on implementation detail for observation only: `account.json` field `auth_key`, `library_items.json`,
  `library.db`, and 401/403 for a web-origin refusal (the design says "refused"; with no lease, only a forbidden status
  distinguishes it from not-found).
- The `http` step must be able to override `Host`; a Go generator has to set `Request.Host`, not a header.
- The `send` cases assume no other stdout lines between requests.
- `engine` is used only for `contract`. All other `stream-engine` use touches the real data root and OS keychain.
- The whole desktop app (UI, services, player, shell commands) is held. TypeScript logic (`src/lib`) has no program.
- Crate README and changelog statements were treated as design for that crate. If they should count as code comments,
  WL-003, HIS-001 (password case), PRG-004, WCH-002 negatives, ACC-003 and SRV-001..004 become weaker.
- Line numbers for provenance point into the snapshot.

## Blueprint usefulness
- Provided outputs: `status` was stale/unavailable for freshness, `architecture` returned nothing (no task given),
  `documentTruth` listed claim lines but marked IMPLEMENTATION-CONTRACT rows "planned" and did not rank documents or surface
  any of the conflicts. Not used for requirements.
- `search` resolved a symbol exactly; reading the files was still needed. `impact` on `record_history` hit its 10 s deadline.
- The documented helper path `...\Orthic Labs\Pulse\Helpers\pulse.exe` did not exist; `...\Programs\Pulse\Helpers\pulse.exe` did.
- The graph did not help find design documents, behaviour, or the safety facts (lazy torrent session, Cinemeta first-run fetch).

## Possible leaked test material (seen, not used as a source of expectations)
- `src/plan/docs/04-VERIFICATION.md:136` (and 137-149): QA journey name `app_launch`, `stream-dev` wait selector
  `[data-testid="provider-appletv"]`, measured results.
- `src/crates/stream-dev/Cargo.toml:17` and `src/crates/stream-dev/src/main.rs:12`: mention an "engine journey" using
  `--qa-engine`. `main.rs:111-123`: QA session arguments.
- `work/freeze.json` (read once for orientation): lists names of excluded test files (`qa/go/...`, `tests/...`,
  `journeys.toml`, `regressions.json`). Names only; no contents.
- `data-testid` attributes throughout `src/src/` (e.g. `App.tsx:231`).
- Outside the snapshot: my session context arrived with a git status block and recent commit titles from another checkout
  (they mention a journey folder, a "J-012" engine journey and a manifest test), plus a CLAUDE.md that only names two rule
  files. I opened nothing there and used none of it. The benchmark owner should strip this from the author's context.

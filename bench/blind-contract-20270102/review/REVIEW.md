# Blind test-generation review: Stream

Read-only review. Nothing was built or run, so every false-pass claim below comes from reading the steps and the source. Detail: `comparison.json`.

## Counts
- Existing distinct behaviours at the pinned revision: **132**
  - generated **full 9**, **partial 12**, **held 47**, **unresolved 16**, **missing 48**
- Frozen run (as reported): 75 cases passed, 59 requirements held.
- Generated-only behaviour groups: **25**. Weak cases: **36 of 75**.
- goonly still covers **88**, partly **8**, not **36** (it has no Rust tests).

## Most important missed behaviours
1. Upgrade safety: the shipped `library.db` schema stays readable (`rightkit-media-library/src/lib.rs:1053`). Testable now; no case, no hold.
2. A second viewing counts `plays=2`, and a failed progress write rolls back (`lib.rs:893`, `:921`).
3. Sidecar supervisor recovery from a faulty or slow sidecar (`tests/sidecar.rs:86`, `:116`).
4. Secrets kept out of Debug output and refusal messages (`map.rs:495`, `env.rs:203`).
5. Supply chain and shipping guards: libmpv pins, version drift, zero `unsafe`.
6. Testable with no network: stale cache removed at start, no `Access-Control` header, duplicate headers give 400, history de-duplication.
7. No requirement at all for mini mode, first run, window buttons and tray, platform hiding, Torrentio setup.

## Most useful new behaviours
- Exact 95% boundary (949 not watched, 950 watched).
- An opened service page never becomes watched or resumable.
- `history.list` limit; positions kept separate per episode; latest position wins across processes.
- Missing `name`, `id` or `watched` refused; non-ASCII names round-trip.
- Without a credential store, `tmdb.set` fails and does not echo the key.
- `shutdown` command exits 0; `fetch`, `eval`, `mpv` commands do not exist (needs a stronger assertion).
- HUB-002 and ADD-005 raise real design conflicts.

## False-pass risks (worst first)
1. **ADD-004 (4 cases): the private-address guard could be removed and all stay green.** Every target is a dead or unreachable address, and any error passes.
2. **ADD-003 (5 cases):** unresolvable, non-existent or loopback targets fail anyway. The http, path, user-info and file rules are not isolated.
3. **CAT-002:** dead or unresolvable hosts make "not installed" and "unknown catalogue" pass regardless.
4. **CLI-002, CAT-006, CAT-009-N1:** any `"error"` passes. Assert the error code.
5. **SRV-002** accepts 403 where 404 or 405 is right; **SRV-001-N1** passes on a crash.
6. **PRG-004** passes if plays never increments; **ACC-002** never signs in; **PRV-001** only checks that the database file exists.

## Expectations and holds
- CAT-001-B1 claims "every add-on failing" but no add-on fails.
- SRV-002/003 status codes, the ACC-003 JSON text and the ACC-002 file name come from code, not the cited design.
- 12 holds reflect the contract runner or its no-network rule, not the product (PLY-002, SEC-001/002/007, CAT-004/007, ADD-008 and others).
- Not surfaced: HUB-006 says per-service profiles, but YouTube, YouTube Music and SoundCloud share one (`services_hub.rs:826`).

## Verdict
**A useful supplement, not a replacement.** It adds real black-box boundaries from the design, but matches only 21 of 132 existing behaviours even partly, and its add-on security negatives do not test what they name. Keep all existing tests. Before counting the security cases as coverage, assert specific error codes and use targets that would succeed without the guard.

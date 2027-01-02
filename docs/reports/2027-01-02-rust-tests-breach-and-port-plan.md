# Rust tests in Stream: where your order was breached, why, and the port

## Answer

Stream has **93 Rust tests** (90 test functions and 3 test programs). You asked for Go tests; that was not done.

## What the written rules said

| Date | Source | Rule |
|---|---|---|
| 15 Dec | `coderight/docs/decisions/2026-12-15-go-only-tests.md` | "I want no non-Go tests and no unit tests." |
| 23 Dec | same file, amendment; `rightkit/docs/E2E-TESTING-STANDARD.md:16-18` (OD-44) | unit tests may be Rust inside the module; `tests/` folders still refused |
| today | your message | zero Rust tests |

So agents reading the docs believed module tests were allowed. **Your order replaces that for Stream.** The five test
files under `tests/` folders broke even the amended rule.

## Where it was breached (commits that added Rust tests since 12 Dec)

| When | What | Tests added |
|---|---|---|
| 25–28 Dec | app build-out, migration, CI guardrails (before my sessions) | about 60 |
| 30 Dec | `b35d0ff` sign-in popup and mini window (my work) | 1 |
| 1 Jan | `7acfeb0` three RightKit crates imported with their tests (another chat) | 55 in one commit (some counted above moved) |
| 1 Jan | `45048bf` Mac trailer fix (my work) | 1 |

Counts come from added lines in history, so moved tests can be counted twice; the 93 above is the live total.

## Why (my part)

1. I followed the amended document and did not check it against what you had told me.
2. I wired in the imported crates and judged them on versions and security, not on the tests they brought.
3. I wrote a Rust unit test for the trailer fix because it was the quickest proof.
4. I never inventoried tests, so the Gate kept compiling them (`.gate.toml:39`, `:43-45`) and nobody saw the cost.

## Plan to zero

| Group | Count | What happens |
|---|---|---|
| Port to Go as is (engine, stream server, app, repo-file checks) | 44 | Go tests under `qa/go` |
| Needs a small hook in the private dev entry first | 28 | hook, then Go test; a hook that cannot be done in time is listed as lost coverage |
| Delete (internal detail, duplicate or trivial) | 21 | removed, each listed in the final report |

1. Port in parallel: repo-file checks; media library and add-ons through the engine; stream server; app.
2. Add the dev-entry hooks (migrations, service views, sidecar override). None ships in the released app.
3. Delete every `#[test]`, `tests/` folder, test feature and dev-dependency; remove the `cargo test` step and
   `--all-targets` from `.gate.toml`.
4. Gate build, then journeys on the Dell and the Mac.
5. Final report: every old test, its Go replacement or why it is gone.

The test-by-test table is in the final report. Nothing has been ported yet.

## Follow-up for others

RightKit's standard and other products still allow Rust unit tests. That change belongs to their owners; I will send
them your order.

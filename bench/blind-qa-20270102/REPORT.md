# Blind QA benchmark: user flows → Go journeys, Stream

**Verdict: the process works up to the door of the app, and no further yet. No journey has run on the real app.** An author who saw only UX documents wrote 106 requirements and 163 flows. They compile to 38 Go journeys on the existing runner and manifest. The released runner (qa/go v0.1.7) hashes the owner's real profile, which is banned, so nothing was launched. An independent reviewer, reading the code, expects 3 of the 38 to fail on the app as it is and calls 22 weak. Keep every existing journey.

## What each claim rests on
| Claim | State | Evidence |
|---|---|---|
| Flows come only from UX documents | shown | `input/freeze.json`, `evidence/blindness-audit.log` |
| Flow file, bindings and Go journeys are generated the same way each time | shown | two runs, byte-identical |
| The journeys compile on the exact commit, beside the app they would drive | shown | Gate run below |
| The journey engine fails when it should | shown on a made-up page only | `qa/go/internal/uxplay/uxplay_test.go`, 15 controls, `evidence/engine-controls.log` |
| Any journey passes or fails on Stream | **not run** | blocker below |
| Any journey catches a planted fault in Stream | **not run** | 20 faults ready in `faults/faults.json` |
| Pictures look right | **not run** | no screenshots exist |
| The same on a Mac | **not run** | |

## Blocker
`rightctl/isolation.go` in qa/go v0.1.7 opens and hashes every file under `OwnerRoots`, before and after a session. Adrian banned direct reads of a live profile, checksums included (2 January 2027). The fix is [rightkit#4058](https://github.com/bogusyogi/rightkit/pull/4058) "QA never touches the owner's data": open, in conflict with main, and by its own text not compiled or tested. I did not build that branch, point the runner at a decoy folder, or start the test program by hand.
**Owner:** RightKit. **Unblocks when:** #4058 is merged, released and its `right-ctl` and `qa-journeys` are stored by Gate on the Dell. Then: pin it, rebuild `stream-dev`, run the 38 journeys twice, run the three fault builds, have a separate agent answer the pictures.

## Pins
| | |
|---|---|
| Product revision | `3042ff029fce20800aa70df2a151d745e46be5ec` (Stream 0.1.16). The branch adds only files for this benchmark; no product code changed |
| UX input | 11 files, snapshot SHA-256 `16b49daa954e1896c07b6ad413213dc21172d94948b2a51db23f15ca0e0ba8fb`, two freezes identical |
| Flows frozen | commit `78be8d06ca791b585e9a08e728b3b4922c2860c8`, 2 January 2027 15:45, before the binder or comparer started work on source or old journeys* |
| Journeys built by Gate | commit `278663bcabf9e5dedeaa426b4b18ec78b839c26e`, run `01798886302901834800-50a4f1`, workspaces `qa-go`, `uxflow`, `stream-dev`: all pass (`evidence/gate-run.log`) |
| Test app that run would drive | `stream-dev.exe` `20cab0d2e1611c9e…`, `stream-engine.exe` `694200bc3763fe38…`, `stream-server.exe` `3bc674e8a404b9f1…`; test program `qa-ux.exe` `b0f4ee71de03d56d…`. Same product source as the revision above, built again, so the bytes differ from the programs stored for that revision |
| Test design used as context | Legion `ff69bf4d06b15c409a7463e0f688ce5193e7df15` |
| File hashes | `SHA256SUMS` |

\* The binder was started a few seconds before the commit; the flow file it read has the committed content (checked by hash).

## How it was done
1. **Freeze.** `uxflow freeze` copies an allowlist of UX documents and drops lines that mention tests, results or journeys. Ranking: dated owner decisions, then the design, then public documents, then the plan. Code, old QA, test plans and results never enter.
2. **Author** (blind) wrote `flows/flows.json`. Each expected outcome cites a line, and the compiler checks the quote is on that line.
3. **Completeness reviewer** (blind, separate) listed 241 rule-like statements with a disposition each and found 16 gaps, 18 weak checks, 5 outcomes no document states and 11 unsupported assumptions. The author answered each once, then the file was frozen. The first draft is kept (`flows/flows-draft1.json`).
4. **Binder** (blind to old QA, sees only the UI source) says where each of 97 things on screen is. It cannot state or change an expectation. Extra clicks the real app needs are recorded apart and are never used to make an outcome true.
5. **Generate.** `uxflow gen` writes the Go journeys, the manifest entries in RightKit's existing format, `generated/flows.html` and `generated/PRODUCT-UX.md`. A word the runner cannot perform holds the flow and is named; nothing is substituted.
6. **Engine.** Before each action it checks that the outcome is not already true, and fails the case as "proves nothing" if it is. Each observation is written to a log before it is judged. Set-up failures are kept apart from product failures.
7. **Fault picker** (blind to tests) chose 20 faults in the UI.
8. **Comparer** (separate, unblinded) read both suites. Full text: `comparison/COMPARISON.md`.

## Counts
| Flows | |
|---|---|
| Written | 163: 111 main, 24 boundary, 16 recovery, 12 failure |
| Current | 144 |
| of these: generated and compiled | 38 |
| of these: held, runner or safety rules cannot do a step | 101 |
| of these: unbound, the app has no such thing or seeing it proves nothing | 5 |
| Pending | 2 |
| Unresolved, each with its question | 17 |
| **Executed / passed / failed** | **0 / 0 / 0** |

These are counts of flows. They are not a share of what a user experiences.

## Compared with the old journeys (by reading, at one commit)
Of 61 behaviours a user can notice that the old journeys assert, runnable new flows cover:
| Complete | Partial | Held only | Conflicting | Absent |
|---|---|---|---|---|
| 5 | 8 | 16 | 1 | 31 |

- **Expected to fail on the app:** UX-013 (drags Stremio, which the app keeps first), UX-056 (sources need a second button), UX-141 (no SoundCloud search on the title page; the design says "a search in each service"). A fourth, UX-069, was a fault in my engine: typing added to the old text. It now replaces it; the frozen flow is unchanged.
- **Weakest:** eleven service flows prove only that a tab lit up. They would pass offline.
- **Lost without replacement:** YouTube Music, first-run notices, watched marks, Torrentio set-up, moving data from the old app.
- **No runnable flow plays a film.** The old journeys do.
- **The engine passes the first-run screen after a restart too.** A first run that comes back is written in the log but does not fail a flow.
- **New here:** reorder and numbered shortcuts, watchlist through the screen, trailers off, update checks off, peer-to-peer switch, title-page search in services.

## Product findings, from reading only
| | Where |
|---|---|
| Resetting a service signs it out at once; the plan asks for a confirmation | `AppSettings.tsx:161`, `02-IMPLEMENTATION-GUIDE.md:142` of the frozen copy |
| Dragging a source probably lands too far: button and icon both carry `data-source` and both are counted | `ProviderBar.tsx:31,104,128` |
| No cache size or location in Settings, which the plan names | UX-109, `02-IMPLEMENTATION-GUIDE.md:189` |
| The first-run Notices screen and the second click for sources are in no approved document | UX-001, UX-056 |

None is confirmed on the running app. None was fixed here.

## Questions only the owner can answer
The 17 questions are in `generated/PRODUCT-UX.md` and `flows.html`. The ones that hold back most flows: what the first launch shows (UX-001), how mini size is entered (UX-118), when something counts as watched (UX-064), and what the user sees when a search, a service or every source fails (UX-036, 051, 094).

## Blindness
| Agent | Tool calls | Opened outside its folders |
|---|---|---|
| Author | 45 | none |
| Completeness reviewer | 43 | none |
| Binder | 128 | one log of its own command |
| Fault picker | 49 | none; it listed the frozen input folder |
| Comparer | 107 | unblinded by design |

Limits: all agents were `claude-sonnet-5-6`, started by one orchestrator (`claude-sonnet-5-6`, later `claude-opus-5-6`) that knows the old journeys and wrote only the input rules, format, compiler and engine. I also chose which owner statements went into `OWNER-DECISIONS.md` and wrote `FIXTURES.md`, which names the public test add-on the old journeys use. Agents' starting context can show commit titles; none is known to have been used. The audit reads what an agent asked for, not what its context was given. The other apps' QA proposals were not opened.

Lines in the audit log are calls that named another path and were read by hand.

## Time and tokens
| Agent | Time | New input + cache writes | Cache reads | Output |
|---|---|---|---|---|
| Author, two rounds | 929 s | 387,737 | 3,434,282 | 105,014 |
| Completeness reviewer | 413 s | 147,180 | 1,303,355 | 35,636 |
| Binder, two rounds | 711 s | 251,625 | 6,305,155 | 57,603 |
| Fault picker | 105 s | 115,360 | 878,917 | 12,780 |
| Comparer | 514 s | 259,118 | 2,616,755 | 45,344 |

Generation takes under a second. Money cost and the orchestrator's own tokens: not known.
Gate refused three earlier builds of this branch: the wrong test step, a build from a linked worktree, and an undeclared test in a journey folder. One more built but stored no pass, because my build step left a file in the repository.

## Proposed shared design, for all products
| Part | Owner | Form |
|---|---|---|
| Flow schema, `uxflow` and the `uxplay` engine | RightKit, one Go copy | as here; apps hold only `flows.json` and `bindings.json` |
| Runner, manifest, receipts | RightKit, unchanged | `journeys.toml`, `qa-journeys`, `right-ctl` |
| `PRODUCT.md` UX requirements with stable IDs | Architect | every flow cites a line; `uxflow check` refuses a quote that is not there |
| Flow definitions | the product | written with the Workorder; `index.json` has `depends_on` and an empty `workorders` list to fill |
| When to run | QA after merge | a journey runs when all its Workorders have landed; reuse a pass only if flow, binding, engine, app and runner hashes are unchanged |

**Changes needed to make it deterministic everywhere**
1. Runner: no owner reads (#4058). Nothing else can start before it.
2. Runner: pointer hover. It alone frees up to 16 held flows, more than any other single addition. Next: keyboard focus on a target, network off, window resize, reading a service page.
3. Binding step is the only part that needs judgment. Stable test IDs for everything a requirement names would make it mechanical.
4. A service tab must say "loaded" or "failed" in a way the page shows, or service flows prove nothing.
5. First-run screens, button order and message texts belong in `PRODUCT.md`. Every gap there became a hold or a question here.
6. Before a generated journey counts: two runs on the same app, its planted faults caught, and its pictures answered by someone other than the author.
7. No old journey is retired on the strength of this suite.

## Reproduce
```
uxflow freeze <repo> 3042ff029fce20800aa70df2a151d745e46be5ec input <blind folder>
uxflow check flows/flows.json <blind folder>
uxflow gen flows/flows.json <blind folder> binding/bindings.json <out>
gate build . --commit <this commit> --workspace qa-go --workspace uxflow --workspace stream-dev
```
Once the runner is fixed: `qa-journeys run --root . --commit <commit> --stored <qa-go> --stored <stream-dev> --stored <tools> --out <dir> --id UX-003`.

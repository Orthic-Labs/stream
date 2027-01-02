# Blind architecture → contract → test benchmark: Stream

**Verdict: useful supplement, not a replacement.** An author who never saw the existing tests turned the design into 105 requirements and 75 executable cases. All 75 pass on the product. They catch 13 of 15 seeded defects, but the reviewer rates 36 of 75 as weak, and the suite matches only 21 of 132 existing behaviours even partly. Keep every existing test.

## Run
| | |
|---|---|
| Product, revision | Stream 0.1.16, `d35a64a383fe3d223d03770a33dd864adf9d8aeb` (tree `ef91ca53`) |
| Machine | Dell, Windows 11 Pro 10.0.26300. **macOS not run.** |
| Author and reviewer | `claude-sonnet-5-6`, two separate agents; reasoning effort left at the default, value not recorded |
| Orchestrator | Claude Code desktop; `claude-sonnet-5-6`, then `claude-opus-5-6` from contract compilation on. It had seen the existing tests, so it wrote only the freeze, the contract format, the compiler and the controls |
| Harness | Claude Code (CLI on this machine reports 2.1.358); simple-gate 0.6.48-dev.7 |
| Graph | Real Blueprint graph of the blind copy: 217 files, 4,541 nodes, 11,458 edges. Symbol search worked. The `architecture` view returned nothing without a task, and it did not surface design conflicts. Requirements came from reading documents, so contracts were **not** derived by Blueprint; the compiler here is hand-rolled |

## Requirements and contracts
| | Count |
|---|---|
| Current | 92 (33 executable, 59 held) |
| Pending | 1 |
| Unresolved, each with its question (`contracts/unresolved.json`) | 12 |
| Cases | 75: 19 positive, 40 negative, 16 boundary |

Every requirement cites a design source. The reviewer found six entries where part of the expectation came from code or a changelog, not the design (ACC-002, ACC-003, SRV-002, SRV-003, HIS-001 group) or did not match its claim (CAT-001-B1).

## Execution
| Run | Pass | Fail |
|---|---|---|
| 1. Exact stored product programs | 75 | 0 |
| 2. Product with 15 seeded defects | 61 | 14 |
| 3. Stub: exit 0, silent | 0 | 75 |
| 4. Stub: exit 1, silent | 1 (SRV-001-N1) | 74 |
| 5. Stub: exit 0, prints `{}` | 0 | 75 |

59 requirements were held and not run. No case was edited after it was frozen, and none failed on the product, so this run found no product defect.

**Seeded defects** (`controls/mutants.py`): 13 caught.
- Missed: M09, any https address installs as an add-on (ADD-003 accepts any error), and M10, `requestId` renamed in search answers (CAT-009 checks only that the value appears somewhere).
- M05 (oldest first) and M15 (limit ignored) fail the same case, HIS-002-B1, so that case cannot tell them apart.
- The defect build is based on `3042ff029f`: the pinned product code plus the later removal of Rust tests and small test-profile additions.

## Compared with the existing tests (132 distinct behaviours)
| Full | Partial | Held | Unresolved | Missing |
|---|---|---|---|---|
| 9 | 12 | 47 | 16 | 48 |

- **Most important misses:** the shipped database schema staying readable; a second viewing counting twice and a failed write rolling back; sidecar recovery from faults; secrets kept out of messages; supply-chain guards; mini mode, first run and window buttons have no requirement at all.
- **New here (25 groups):** exact 95% boundary, an opened page never counts as watched, per-episode positions, missing-field refusals, TMDB key refused with no credential store.
- **Worst false-pass risk:** ADD-004. By reading, the private-address guard could be removed and all four cases would stay green, because each target is unreachable anyway. Not confirmed by running.
- **Genuine constraints:** public https add-ons, real accounts, the torrent session (it opens a firewall prompt) and the desktop window. The reviewer judged 12 other holds to be limits of this runner, not of the product.

Detail: `review/REVIEW.md`, `review/comparison.json`.

## Blindness
- The author made 108 tool calls. `input/audit.py` found none that opened a file outside the blind folder.
- Small leaks remained: commit titles in its session context, names (not contents) of excluded test files, one QA journey name in a plan document, and crate changelogs describing fixes the old tests mirror. None is known to have set an expectation, but WCH-002, HIS-001-B1, WL-003 and PRG-004 are not fully independent.

## Time and tokens
| Stage | Wall time |
|---|---|
| Blueprint graph | 4 s |
| PRODUCT.md and contracts (author) | 821 s |
| Compile contracts and tests | not timed separately |
| Run 1 through Gate | 15 s, of which the suite took 10 s |
| Defect build (control) | 225 s plus 315 s in the queue |
| Independent review | 753 s |

| Agent | New input + cache writes | Cache reads | Output |
|---|---|---|---|
| Author | 331,287 | 3,510,532 | 55,009 |
| Reviewer | 300,882 | 4,532,542 | 49,131 |

Orchestrator tokens and model cost: unknown. Interventions: one re-freeze before authoring, to remove results and journey names. Suite retries: none.

## Reproduce
```
python -I input/freeze.py <repo> d35a64a383fe3d223d03770a33dd864adf9d8aeb <blind folder>
python -I gen/gen.py author/requirements.json <out>
gate build . --commit <this commit> --workspace blind-contracts
```
The Gate step needs the three stored programs at the paths in `.gate.toml`, which exist only on this Dell. Elsewhere, set `SUT_DEV`, `SUT_SERVER` and `SUT_ENGINE`, then run `go test -count=1 -v ./...` in `suite`.

Two compiler runs gave identical output: `gen/hashes-run1.json` and `gen/hashes-run2.json`. Blind input SHA-256: `ebb1e7528bc213617568848a9bd26faf69b80151f9236a8e03913407371e3bb3`. File hashes, including PRODUCT.md, contracts, suite and evidence: `SHA256SUMS`. One user name in `author/blueprint-status.json` is masked.

Product programs in run 1, first 16 hex digits of SHA-256, equal to what Gate stored: `stream-dev.exe` 66c8d6132cf510b6, `stream-engine.exe` 3013657edf3f934e, `stream-server.exe` 4637203278a1b25c.

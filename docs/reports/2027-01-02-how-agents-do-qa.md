# Proposed way of working: how an agent does QA

Status: proposal for Adrian. Nothing here is a rule until you accept it.

## In one paragraph

A journey is a Go test that drives the app through its control server (`right-ctl`) and proves what the user can do (UX).
At named points inside the same journey it takes a screenshot. An agent then looks at each screenshot against a written
expectation and records a verdict (UI). A release needs both: every journey passed, and every screenshot judged.

## What exists today, and what is missing

| Part | Today | Missing |
|---|---|---|
| Driving the app | `right-ctl` clicks, types, drags, reads the page, takes screenshots | cannot address child webviews (service pages, popups); no hover helper in Go |
| Journeys | Go tests listed in `journeys.toml`, run by `qa-journeys` | no required list of screenshots per journey |
| Screenshot review | none; Stream only checks file size (J-002) or saves on failure | who looks, against what, and where the verdict goes |
| Receipts | pass/fail per journey | screenshots and verdicts are not part of the receipt |
| Baselines | a pixel-diff method exists in Legion's visual audit | nobody owns or approves a baseline |

## The procedure

1. **Before code.** For each change, write in `journeys.toml` what the user does and what they must see. A fix for a
   bug the user found must name the journey step that would have caught it, or say why none can.
2. **Write the journey in Go.** One user goal per journey. Assert behaviour (page state, files, process), never a sleep.
3. **Name the screens.** Each journey declares its shots, each with one sentence of expectation, for example
   `mini-player: no title bar, one small restore button top right, video fills the window`.
4. **Run.** Only `qa-journeys check`, then `run`, on Gate-stored builds, on a separate test profile, headless.
   Never the installed app, the real profile, or a Go test run directly.
5. **Judge every shot.** The agent opens each image and records `pass`, `fail` or `cannot tell`, with one line of
   reason. A screenshot that exists but was not opened counts as `not run`.
6. **Independent look.** For a release, a second agent that did not write the change judges the same shots.
7. **Baseline.** An image becomes the baseline only when you approve it. Later runs diff against it; a changed area
   must be explained or it fails.
8. **Report.** One table per machine: journey, result, shots, verdict, what could not be tested and why. That table
   is the evidence you check before a release.

## Blocked rules

- Cannot be observed (child webview, hover, real sign-in): mark `blocked`, name the tool gap, add a manual check with
  a screenshot. Never report it as passed.
- Passed only on a second run: report both runs.

## Tool work needed (owner: RightKit)

1. Address child webviews by label (DOM read, click, screenshot).
2. Hover in the Go client.
3. `shots` with expectations in `journeys.toml`; verdicts and image hashes in the receipt; `verify` fails if a shot
   has no verdict.

## Decisions only you can make

1. **Which build is judged?** One document says the installed release build, another the private dev build.
   Proposed: journeys on the private dev build, plus a short installed-app smoke before release.
2. **Data.** Documents disagree on real versus made-up data. Proposed: made-up only, real data only when you name a run.
3. **Who approves baselines?** Proposed: you, once per screen.

## Sources and limits

Source study of RightKit docs and tools, Stream's journeys and the Legion QA skill; nothing was run for this report.
Child content in screenshots and hover on a hidden desktop are unverified.

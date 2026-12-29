# Regression coverage: stream

**10 of 10 known reproducible failures are caught directly (100.0%).** The target is 9 of 10 (90%, rounded up). Target met.

- Revision: `70c52dfff6269e8ccf66c2870a1adb31ed485310`
- Register: `1 e87890cbcc34d91e82daab82c9aa64ed9386aed8d0accda48a9f8cd99c4465b9`
- Baseline: 0 direct; change +10
- Outside the count: 1 excluded, 0 unknown

Only direct cases count: the check failed on the broken revision for the recorded reason and passed on the fixed and current ones.

| Group | Cases |
|---|---|
| direct | 10 |
| rejected | 0 |
| partial | 0 |
| rollback | 0 |
| blocked | 0 |
| untested | 0 |

| Case | Platform | Failure | Group | Why or evidence | Impact | Times seen |
|---|---|---|---|---|---|---|
| R4 | windows | Cold-open Apple TV or JioHotstar in Stream | direct | evidence/R4-broken.log | high | 2 |
| R1 | any | Launch renamed Stream 0.1.16 against a profile migrated from playright | direct | evidence/R1-broken.log | high | 1 |
| R2 | any | Stage libmpv libraries during packaging | direct | evidence/R2-broken.log | high | 1 |
| R7 | any | Return to Stremio Home while SoundCloud or YouTube Music is playing | direct | evidence/R7-broken.log | high | 1 |
| R8 | any | Enter HTML5 video fullscreen on JioHotstar or another provider | direct | evidence/R8-broken.log | high | 1 |
| R3 | any | OS credential store error during legacy playright credential migration | direct | evidence/R3-broken.log | medium | 1 |
| R6 | any | Open trailers repeatedly or open many local files in one session | direct | evidence/R6-broken.log | medium | 1 |
| R9 | any | Build dev app under Gate or CI with custom CARGO_TARGET_DIR | direct | evidence/R9-broken.log | medium | 1 |
| R10 | any | Dispatch build-release.yml on GitHub Actions | direct | evidence/R10-broken.log | low | 1 |
| R5 | any | Open any streaming service while its page is loading | direct | evidence/R5-broken.log | low | 1 |

## Excluded

- X1: rightkit-control 0.6.14 get_webview_window multiwebview bug lived in external RightKit crate, fixed in rightkit-control 0.6.16

This measures the checks. It does not approve a release.

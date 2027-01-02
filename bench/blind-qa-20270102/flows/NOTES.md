# Notes

Ranks: OWNER-DECISIONS 1, DESIGN 2, README / PRIVACY_NOTICE / right-listings 3, 05 / 02 4, 01 5, 00 history.

## Conflicts and which rank decided
| Topic | Lower statement | Decided by |
|---|---|---|
| Layout: 56 px rail plus 48 px top bar | 01:62, 01:68-76 | DESIGN title bar (2). The fate of back/forward/reload/close/browser buttons is unresolved |
| Hidden services: one warm, 120 s, destroyed; `maxWarm` | 01:89-122 | DESIGN: last three kept, as long as Stream is open (2) |
| SoundCloud keeps playing on Home; `keep-playing`, `exclusiveAudio`, background audio | 01:109, 01:159, 02:151, 02:143 | DESIGN "Leaving a source stops it" (2) |
| Tray "stop background audio" | 02:199 | Same; left out of the tray flow |
| Warm time setting | 05:38 | DESIGN (2); no flow asks for the setting |
| Progress reported to the Stremio library; account progress sync | 02:180, 02:162 | PRIVACY "does not write your history or lists" (3) |
| Home rows Continue Watching, Recently Opened, Watchlist | 02:197 | DESIGN Home order (2) differs; left unresolved because DESIGN does not forbid more rows |
| Player controls over the picture; React controls over a transparent page | 01:177-178, 02:176 | DESIGN: beside the picture (2) |
| Loopback add-on allowed if approved | 01:172 against 02:163 | 02 (4) refuses loopback; approval is asked in the unresolved add-on flow |
| Off-list navigation logged and listed on Home (`log` mode) | 01:138 | 02:81 (4): leaves for the system browser; `log` mode is M0 only |
| Publisher | right-listings "Damned Ventures LLC" against README/PRIVACY "Rotten Hand LLC" (same rank) | Not something the app is shown to display, so no flow; the owner should still fix one |

## Stale statements
- 02:5, 05:7, 01:5, 00:100-101 say nothing was compiled or run; README:9 says the app is in use.
- 01 wireframe, caps and background policy table (see above); 01:11 "rail" wording.
- 01:185 `souvlaki` (05:89 replaces it); 00 as a whole is history.
- DESIGN:41 table "Canvas" column describes what was not built; only the "App" column is expected.

## Judged not to be user requirements
- OWNER-DECISIONS:15-16: rule for how testing is done.
- DESIGN:3, 7 (tokens, variables), 32 (file names), 9-10 headings: source or code facts. "Fonts bundled, never fetched" is an implementation fact; only the typeface is visible.
- README:1-3, 9, 17-19, 22-28: translations, logo, release status, platforms, licences.
- PRIVACY:3-9 (what the server receives), 11 (when checks run is in REQ-SET-1), 18, 21, 25-26, 29-31, 32-33, 35, 37, 39 "does not keep the password", 40-41, 46-52: data-flow statements, children, contact. Nothing on screen to check. The six-hourly timing has no flow that can observe it.
- right-listings.json: store and package metadata.
- 05 sections 1, 2, 4, 5, 6, 7, 8, 9, 10, 11: source basis, package ownership, dependencies, trust boundaries, build gates, open decisions. User-visible parts taken: 05:30, 05:38, 05:102. M13 licence/Pro: "no tier is invented". M16/M18 covered by DATA-1 and SET-1.
- 02 sections 0-4 (rules, prerequisites, repository, spikes), 10 (release), 11 (command names, except where a command implies an action), 12 (agent process), 02:155 (memory), 02:164 UI composition, 02:181 "macOS separate window" and 02:182 (delivery stage), 02:188-190 server internals and secrets.
- 01 sections 2, 3, 5.1-5.3 internals, 6 (engine choice, merging by id), 7 encoder and mpv options, 8, 10, 11, 12 ("targets to measure against, not claims", 01:230), 13, 14.
- 01:18-21 "Not being built": exclusions with nothing to observe. 01:186 local media library is out of scope.
- 01:146-150 external-browser backend or "unsupported" mark: a fallback that needs owner approval per service; none is recorded, so no flow.
- 00: history.

## Places I was unsure
- **First run.** No document describes first-run screens or the start screen. The `go-home` block only clicks the Stremio source (UX-001 asks).
- **Where things are.** No document says how Discover, Calendar, Search, add-on management, Settings or mini size are reached. Targets are described by purpose. Add-on management may be inside Settings.
- **Playing a named source.** I assumed clicking a source in "How was this picked?" plays it. DESIGN says it lists every source, not that the list plays. Almost every player flow depends on this.
- **Mute persistence.** FIXTURES implies muting Silent keeps later sources muted; no product document says so. Within one run it is assumed (FIXTURES procedure); after a restart or a helper crash no flow relies on it. The runner should confirm it first.
- **State names.** "selected" for the open source, "pressed" for mute and "checked" for switches are my reading of what the user sees.
- **Watchlist.** Only that the control changes and stays changed is asserted; no label is given.
- **Trailer location.** Assumed to be on the title page; no document says.
- **Quality tiles.** "720p" for Direct comes from FIXTURES. I assumed sources with no stated quality add no 1080p or 4K tile.
- **Inception** is used as a real Cinemeta title; not checked.
- **Update checks, peer-to-peer.** "On by default" and "off by default" for those switches come from "You can turn this off" and 05:157.
- **Milestones.** M-numbers in 02 are read as build order, not as "not built". Only "Not built" in DESIGN:48 is marked pending.
- **Tray, single instance, window state** come only from rank 4 (05, 02); DESIGN is silent.
- **Dead source (UX flow "A dead source hands over").** Which source takes over is not given; only that playback goes on. With peer-to-peer off, it must not be the torrent.
- **Size of the set.** 163 flows is above the expected 40 to 70: flows were kept single-purpose, and many are held.

## Revision after the completeness review

### Navigation and setup assumptions that remain
1. Discover, Calendar, add-on management, Settings and the search field each have some control that opens them (by purpose).
2. Clicking a source in "How was this picked?" plays it. Support for "a direct link stream plays": 02:166.
3. The Big Buck Bunny title page is reached through the add-on list "QA film", wherever the app shows it (no Home shelf is assumed as an outcome).
4. Player and title pages have a Back control. Player controls come back on hover (OD-01 "like the player controls"); every flow that reads or presses them hovers first, so the current runner holds it.
5. Choosing a source of a title with a saved place starts at that place (the resume is documented, README:14; the control is not).
6. Mute carries over from Silent to later sources within one run (FIXTURES procedure).
7. The profile reset, Stremio sign-in and show/hide controls exist somewhere; only show/hide and TMDB key are assumed to be in Settings (05:38).
8. Mini size is entered by making the window small.
9. The open source can be given keyboard focus (UX-012).

A question worth adding for the owner: does a key press bring the hidden player controls back? If yes, many held player flows become runnable.

### Findings
| Finding | Verdict | What changed, or why not |
|---|---|---|
| M1 | Accepted | UX-123: five services; the two certainly kept come back without reload, the first reloads (whether "last three" counts the open one is ambiguous, so the second is not checked) |
| M2 | Accepted | UX-124 |
| M3 | Accepted | UX-125, 126; choosing the torrent is an `other` step so a torrent is never started by the runner |
| M4 | Accepted | UX-127 |
| M5 | Accepted | UX-128 |
| M6 | Partly | UX-129 shows a saved place after quitting mid-film. The exact position cannot be checked silently: UX-130 unresolved |
| M7 | Accepted | UX-131 |
| M8 | Accepted | UX-132 |
| M9 | Accepted | UX-133, held on "follow"; UX-049 stays unresolved |
| M10 | Accepted | UX-134, 135 |
| M11 | Accepted | UX-136 |
| M12 | Accepted | UX-137 to 141; UX-054 now opens the named service |
| M13 | Accepted | UX-142 |
| M14 | Accepted | UX-143 (shortcut help), UX-144 (show again) |
| M15 | Accepted | UX-145 to 153 (Up, fonts, tabs, hover click, no skip, no review cards, private and link-local) |
| M16 | Accepted in part | UX-154 popups, 155 command line, 156 GUI_REQUIRED (pending: "to add"), 157 DevTools, 158 no account. External-browser badge rejected: conditional on an owner approval that is not recorded (01:149) |
| W1 | Accepted | Quote now unique to PRIVACY:44; the generator refuses ambiguous quotes |
| W2 | Accepted | UX-037 unresolved; UX-067, 068 check the installed list instead of a Home shelf |
| W3 | Accepted | UX-059 unresolved |
| W4 | Accepted | Only "no second window" |
| W5 | Accepted | Only "paused while asleep" (02:179) |
| K1 | Accepted | UX-116 remembers the time, waits, requires it to move |
| K2 | Accepted | UX-100 waits 45 s and requires the position not to have moved on |
| K3 | Partly | http: also proves Install works with the https address; loopback, private, link-local: a valid manifest is served (held). A refusal message is not required: no document gives one (UX-071 asks) |
| K4 | Accepted | One seek flow per service: UX-029 and UX-159 to 163 |
| K5 | Accepted | Picture absent added |
| K6 | Accepted | Advance, pause, resume in UX-026, 077, 078, 079 |
| K7 | Accepted in part | UX-075 shows the controls, then requires them gone by about 4 s. No separate panel-hiding check: the test film offers no panel that a document names |
| K8 | Accepted | Exact positions from a paused 0:00, with 2 s tolerance |
| K9 | Accepted | Must be lower (observed as `other`, the format cannot compare levels) |
| K10 | Accepted | Starts from a known position, requires at least it, then movement |
| K11 | Partly | Titles must fit the mood and come from those loaded. Restoring on a second click rejected: no document says how a mood is cleared |
| K12 | Accepted | Named title in the hero and no saved place; "popular" cannot be proven |
| K13 | Accepted | Scroll must change the first card |
| K14 | Accepted | Picture check of an explanation |
| K15 | Accepted | Picture check of exactly one play button |
| K16 | Rejected | No document says what an unfollowed Calendar shows (UX-049); content is covered by UX-133 |
| K17 | Accepted | UX-123 |
| K18 | Accepted | Picture of normal size and the film moving; no pixel size is invented |
| N1 | Accepted as assumption | List above |
| N2 | Partly rejected | 02:166: a direct-link stream plays. Kept |
| N3 | Accepted for the player | Hover before controls. Title-page Back kept: DESIGN:25 names Back |
| N4 | Accepted | No flow plays a sound source after restart; crash flow goes through Silent again |
| N5 | Accepted | UX-090 has a hold: never where the next source is the torrent |
| N6 | Rejected | `resize_window` already holds these flows; OD-06 speaks of a size, UX-118 keeps the question |
| N7 | Noted | Assumption 5 |
| N8 | Partly | Sign-in and reset no longer assume Settings. Show/hide stays: 05:38 puts visibility under settings |
| N9 | Accepted | UX-012 focuses the open source, so both readings agree |
| N10 | Accepted | No genre label; `other` step |
| N11 | Accepted | Volume, mute and full-screen flows pause Silent first |
| Q1 | Accepted | UX-024 current (README:13, 01:209) |
| Q2 | Accepted | UX-036 current; wording of the error is still open |
| Q3 | Rejected | DESIGN:24 ends with unspecified "shelves", which could hold a watchlist; it does not say there is no such row. UX-042 stays unresolved |
| Q4 | Accepted in part | UX-158; welcome and terms screens stay in UX-001 |
| Q5 | Accepted in part | Link-local flow added; how to approve a local add-on stays open |
| Q6 | Accepted | UX-035 current (05:31), opening it is an `other` step |

# Blind QA: new user-flow journeys against the existing ones

Head ff3d066. Source reading only: nothing was built, run or launched. Every "fails" or "passes" below is a prediction from code. Counts are counts of flows and behaviours, not a share of what a user experiences. Data: comparison.json.

## Findings, most important first

1. **The new suite does not replace the old one.** Of 61 user-facing behaviours the old journeys assert, an executable flow covers 5 fully and 8 partly; 16 sit only in non-executable flows, 1 conflicts, 31 are absent.
2. **Four executable flows should fail on the app as it is.**
   - UX-013 drags the first source, which is Stremio; the app pins it first (src/components/ProviderBar.tsx:84-101). DESIGN.md:14 says sources reorder and does not mention a pin.
   - UX-056 expects the source list right after "How was this picked?". It needs a second button, and the runtime presses that extra button only for non-outcome checks (qa/go/ux/runtime_test.go:172).
   - UX-069 types the https address into a field still holding the refused http one (src/views/Addons.tsx:29-37; runtime_test.go:388-393). Assumes typing does not replace the field.
   - UX-141 expects a SoundCloud search on the title page; only "video" services are listed and SoundCloud is "audio" (src/views/Detail.tsx:214, src-tauri/resources/services.json). DESIGN.md:46 says "a search in each service": a real document/product disagreement.
3. **Eleven service flows prove only that a tab lit up** (UX-003 to 008, 052, 137 to 140). The tab is marked before the page loads and stays marked when it fails (src/App.tsx:174-194). Offline, blank page, error page or unsent search all pass. Old J-004 checked for the failure notice.
4. **The new runtime hides a first-run regression.** After every restart it silently presses through the first-run screen if it comes back (runtime_test.go:101-132, 414). Old J-003 failed on that. The licence and notice links and "nothing to accept" are also no longer checked.
5. **UX-132 cannot catch a removal that was not saved.** The button reads "+ Watchlist" before the stored list loads (src/views/Detail.tsx:44, 75), which is what the check waits for.
6. **Lost with no replacement, executable or held:** YouTube Music; hidden service staying hidden after restart; Torrentio setup; watched marks; torrent cache deletion; migration of the old app's data and sign-ins; shared Google profile; another app's settings file left alone.
7. **Playback is not tested at all by the executable flows.** No flow starts a video. Old J-007 proved direct and torrent playback, seeking, pause, mini player and cache deletion; J-010 proved dead-source handover. (Old J-007 starts a real torrent, which the new safety rules forbid.)
8. **Possible product defect neither suite would see.** Drag reordering counts elements with `data-source`, and both the button and the icon span inside it carry it (ProviderBar.tsx:31, 104-105). A dragged icon should land about twice as far as intended. Not run; worth one manual drag.
9. **The cheapest large gain is a pointer "hover" action:** it is the only missing piece for 16 held flows (13 if 073, 079 and 084 are set aside: weak picture binding, needs a real OS click, missing mute state). Player controls hide without it. Old journeys show them with the F9 key.
10. **Half the holds are not runner limits.** Of 101 held: 49 runner action or observation list, 17 product shape (service pages are a native view the runner cannot read), 14 missing test material, 13 safety rules, 8 document silence. 17 more flows are unresolved only because documents do not say.

## 1. Old behaviours and how new flows cover them

complete = an executable flow asserts it at least as strongly; partial = something lost; held = only a non-executable flow; conflicting; absent. Flow numbers are UX-nnn. Notes per row are in comparison.json. D = qa/go/desktop, E = qa/go/engine.

| id | journey, place | behaviour | new | flows |
|---|---|---|---|---|
| OLD-01 | J-002 D/launch_test.go:22 | App launches and draws its page | complete | 002 |
| OLD-02 | J-002 D/launch_test.go:24 | Home shows a Cinemeta shelf with posters | partial | 002 043 |
| OLD-03 | J-002 D/launch_test.go:27 | Home is drawn with poster art, not blank | absent |  |
| OLD-04 | J-003 D/shell_test.go:99 | First run links licence, privacy notice and third-party notices | absent | 001 158 |
| OLD-05 | J-003 D/shell_test.go:105 | First run asks nothing to be accepted | absent |  |
| OLD-06 | J-003 D/launch_test.go:105 | No acceptance is recorded | absent |  |
| OLD-07 | J-003 D/launch_test.go:109 | Setup is saved and not shown again on relaunch | absent |  |
| OLD-08 | J-003 D/launch_test.go:119 | A settings file owned by another app is not rewritten | absent |  |
| OLD-09 | J-004 D/shell_test.go:64 | Netflix, Prime, JioHotstar, Apple TV, YouTube, SoundCloud load from the title bar without a failure notice | partial | 003 004 005 006 007 008 |
| OLD-10 | J-004 D/shell_test.go:68 | YouTube Music opens from the title bar | absent |  |
| OLD-11 | J-004 D/shell_test.go:83 | Google services and SoundCloud share one sign-in profile (Windows) | absent |  |
| OLD-12 | J-005 D/shell_test.go:104 | Repeated switching between services keeps working without a freeze | partial | 010 022 023 123 |
| OLD-13 | J-005 D/shell_test.go:110 | Mini mode can be turned on over a service page | absent | 118 |
| OLD-14 | J-008 D/shell_test.go:135 | A service turned off in Settings leaves the title bar at once | complete | 110 |
| OLD-15 | J-008 D/shell_test.go:138 | Settings confirms the choice was stored | absent |  |
| OLD-16 | J-008 D/shell_test.go:145 | A hidden service stays hidden after restart | absent | 110 |
| OLD-17 | J-008 D/shell_test.go:155 | A hidden service can be shown again | complete | 144 |
| OLD-18 | J-008 D/shell_test.go:134 | Log-only navigation switch starts off and resets on restart | absent |  |
| OLD-19 | J-008 D/shell_test.go:143 | Settings and legal receipt stored under the app's former name are kept | absent |  |
| OLD-20 | J-008 D/shell_test.go:157 | Legal, About and Updates settings sections are visible | partial | 105 |
| OLD-21 | J-008 D/shell_test.go:163 | Check now gets an answer | absent | 105 106 |
| OLD-22 | J-011 D/shell_test.go:224 | The mini button makes the window small over a service page | conflicting | 114 115 116 118 |
| OLD-23 | J-011 D/shell_test.go:217 | A remembered mini size outside the limits is held to them | absent |  |
| OLD-24 | J-011 D/shell_test.go:228 | The mini button reports that mini mode is on | absent |  |
| OLD-25 | J-011 D/shell_test.go:232 | Mini mode has no title bar, service buttons or settings button | held | 114 |
| OLD-26 | J-011 D/shell_test.go:239 | Restart brings the normal window back | held | 117 |
| OLD-27 | J-007 D/stremio_test.go:81 | A stream add-on installs by address and is listed | complete | 066 |
| OLD-28 | J-007 D/stremio_test.go:148 | A source plays and its clock advances | held | 072 073 |
| OLD-29 | J-007 D/stremio_test.go:175 | The film plays inside Stream, not in a separate window | held | 072 073 |
| OLD-30 | J-007 D/stremio_test.go:176 | Forward 30 seconds button seeks | held | 080 082 |
| OLD-31 | J-007 D/stremio_test.go:181 | Pause and resume with the player button | held | 077 078 079 |
| OLD-32 | J-007 D/stremio_test.go:185 | The subtitles button opens its panel | held | 088 |
| OLD-33 | J-007 D/stremio_test.go:236 | Mini player from the player: small window, no title bar, small restore button, full size again | held | 114 115 |
| OLD-34 | J-007 D/stremio_test.go:227 | Mini player remembers corner and size and applies limits | absent |  |
| OLD-35 | J-007 D/stremio_test.go:192 | A torrent asks for consent before it connects | complete | 102 |
| OLD-36 | J-007 D/stremio_test.go:194 | Allow and play: the torrent plays and resumes where the direct stream was | held | 103 099 |
| OLD-37 | J-007 D/stremio_test.go:197 | The player says the stream is peer-to-peer | absent |  |
| OLD-38 | J-007 D/stremio_test.go:202 | The torrent's cache is deleted when playback stops | absent |  |
| OLD-39 | J-007 D/stremio_test.go:206 | Home offers to resume after watching | held | 040 101 129 |
| OLD-40 | J-007 D/stremio_test.go:213 | After a service was open, a film still plays inside Stream | absent |  |
| OLD-41 | J-009 D/stremio_test.go:281 | Add-on Configure refuses http and name-in-address with a message | partial | 069 |
| OLD-42 | J-009 D/stremio_test.go:289 | Torrentio options are chosen and saved | absent |  |
| OLD-43 | J-009 D/stremio_test.go:302 | Exactly one Torrentio is listed after saving | absent |  |
| OLD-44 | J-009 D/stremio_test.go:305 | Reopened Torrentio options show what was saved | absent |  |
| OLD-45 | J-010 D/stremio_test.go:332 | Discover filters by genre | held | 044 |
| OLD-46 | J-010 D/stremio_test.go:334 | Back from a title keeps Discover's filter | held | 046 |
| OLD-47 | J-010 D/stremio_test.go:344 | Discover switches to series | held | 134 |
| OLD-48 | J-010 D/stremio_test.go:346 | An episode marked watched stays marked when reopened | absent | 064 |
| OLD-49 | J-010 D/stremio_test.go:375 | A dead source is replaced automatically | held | 090 |
| OLD-50 | J-010 D/stremio_test.go:378 | Back from the player removes the player | held | 100 |
| OLD-51 | J-001 E/library_test.go:64 | Resume is offered only for unfinished titles | held | 101 059 |
| OLD-52 | J-001 E/library_test.go:81 | A finished latest episode stays off Continue watching | absent |  |
| OLD-53 | J-001 E/library_test.go:99 | Watched marks count once per viewing and can be set and cleared | absent | 064 |
| OLD-54 | J-001 E/library_test.go:30 | Watchlist add and remove are stored | partial | 063 132 |
| OLD-55 | J-001 E/library_test.go:15 | Opened pages are kept https-only, deduplicated, newest first | absent | 042 |
| OLD-56 | J-001 E/addons_test.go:38 | Add-on names and descriptions are cleaned and bounded | absent |  |
| OLD-57 | J-001 E/addons_test.go:57 | Unsafe add-on addresses are refused; stremio:// means https | partial | 069 |
| OLD-58 | J-001 E/addons_test.go:78 | A refusal does not repeat the secret part of an add-on address | absent |  |
| OLD-59 | J-001 E/addons_test.go:94 | With no key store a stored Stremio sign-in lasts one run | absent |  |
| OLD-60 | J-001 E/migration_test.go:50 | The old app's data, sign-ins and sign-outs migrate once and are not undone | absent |  |
| OLD-61 | J-001 E/addons_test.go:169 | Titles, episodes, trailer and search results arrive from Cinemeta without duplicates | partial | 050 061 107 |

Not user-facing, one line each:
- J-001: CLI and sidecar command table, exit codes (E/engine_test.go:74-157).
- J-001: opaque stream ids, no addresses in source lists (E/addons_test.go:116).
- J-001: watchlist poster filtering, refused bad ids and over-large calls (E/library_test.go:30-48, 137-168).
- J-012: stream server version, arguments, cache cleanup, shutdown, control refusals, loopback HTTP guard (qa/go/streamserver/streamserver_test.go:45-50).

The one conflict is OLD-22: old uses the mini button, held flows resize the window. No document says how mini size is entered (UX-118), so the documents support neither.

## 2. What new asserts that old does not

**Executable:** featured title with no history (002); title bar look, mostly an unanswered picture (016); back to Home from a service, Ctrl+number, drag reorder (010, 011, 013); no "Not in English" mood (039); Calendar opens (048); search a film (050); title-page service search (052, 137-141); one play button, real qualities, score and reviews (055, 061); how a source was picked (056); watchlist through the screen across restart (063, 132); only Cinemeta at first, add-on survives restart, removal on screen (065, 067, 068); peer-to-peer switch (104); update checks off and stay off (105); trailers on and off (107, 108).

**Held only:** service pages, sign-in, stop on leave, kept pages, downloads, seek per service; title bar hover, focus, Alt+arrow, light mode, fonts; player controls, keys, volume, full screen, tracks; handover, errors, sleep; saved place; window, tray, media keys, second launch, CLI, devtools; mini by resizing; Discover choices, calendar contents, palette, help, moods, TMDB; torrent, account, private add-on addresses. Ids in comparison.json.

Both suites assert: add-on install by address and the torrent consent question (UX-066, 102).

## 3. The 38 executable flows

Shared risks for all: the first-run screen is looked for for only 3 s (runtime_test.go:115), so a slow start fails every flow; most need live network. Flows using the QA add-on (055, 056, 063, 102, 132) click a Home poster without waiting for rows to settle, which old J-010 had to do (D/stremio_test.go:360-361). Whether the runner's element text includes the collapsed tab name was not verified; if not, every `bar.open` check fails.

| flow | verdict | weak step and why |
|---|---|---|
| 013 | fails | drags pinned Stremio |
| 056 | fails | source list never revealed for an outcome |
| 069 | fails | second address typed onto the first |
| 141 | fails | no SoundCloud choice on the title page |
| 003-008 | weak | `bar.open` true on click, even if the page never loads |
| 052, 137-140 | weak | same; search text and result never looked at |
| 132 | weak | after restart, default button text satisfies the check |
| 016 | weak | "Stremio" is true at launch; the look is an unanswered picture |
| 108 | weak | 5 s of "no trailer" can elapse before YouTube would start |
| 002 | weak | any hero passes; title and art are a picture only |
| 010 | weak | a service view left covering Home is invisible to the runner |
| 048 | weak | an empty or broken Calendar passes |
| 055 | weak | the only automatic outcome is a play button that may be disabled; tile checks are real |
| 061 | weak | presence only; the button is never pressed |
| 068 | weak | "stays absent" has no proof the list loaded after restart |
| 104 | weak | checkbox only, no persistence or effect; target chosen by section position |
| 110 | weak | no restart; passes if all service buttons vanish |
| 011 | adequate | selection moves between two sources |
| 039 | adequate | moods seen, then the absence |
| 043 | adequate | needs Cinemeta |
| 050 | adequate | Enter itself unproven (results appear while typing) |
| 063 | adequate | waits for the saved state after restart |
| 065, 066, 067, 144 | adequate | direct change, precheck works |
| 102 | adequate | warning wording is a picture; if the gate broke, a real torrent would start |
| 105 | adequate | proves the switch persists, not that checks stop |
| 107 | adequate | may fail falsely: YouTube blocked or reduced motion on |

Totals: 4 expected to fail, 22 can pass while broken in the way named, 12 adequate.

Pictures are saved, not judged (runtime_test.go:167-170): until someone answers them they assert nothing.

## 4. The old journeys

| journey | weak or implementation-derived |
|---|---|
| J-002 | "Art is drawn" is a screenshot file over 600 KB (D/launch_test.go:14-31); Cinemeta is a text match. |
| J-003 | Reads app files: receipt lacks two words (an empty file passes), settings contain `onboarding.state` (D/launch_test.go:105-112). |
| J-004 | "Opened" means a toolbar button and no spinner or alert, not page content (D/shell_test.go:45-62); profile folder names are internal (83-95). |
| J-005 | Same definition of opened; freeze is only implied by timeouts. |
| J-007 | Strong on playback. Pause is read from the button label, not the clock (181-184); separate-window check is a string match (216); cache counted as files on disk. Starts a real torrent. |
| J-008 | Edits stored namespaces by hand; asserts former-name migration by internal file fields (D/shell_test.go:128-151). Check now needs the release server. |
| J-009 | Depends on live torrentio.strem.fun; positional selectors (D/stremio_test.go:292). |
| J-010 | Genre by "third button"; "keeps its place" compares only the summary text; watched mark not checked across restart; dead-source pass is "some clock advanced". |
| J-011 | Writes and reads `shell/mini.json` directly. |
| J-001, J-012 | Black-box protocol checks; J-001 needs live Cinemeta and the pinned add-on. |

**Owner's real profile.** Journeys read and write the separate `stream-test` data or scratch folders. Both desktop suites hand the runner three paths in the installed app's data (settings.json, legal-receipt.json, library.db) to prove them unchanged (qa/go/internal/streamapp/app.go, `OwnerDocuments`). qa/go/ux/main_test.go:38-40 says only a newer RightKit compares paths; an older one hashes the files, which reads them. The pin is qa/go v0.1.7 (qa/go/go.mod); which behaviour it has was not checked. Old J-001's `legacy-running` check (E/migration_test.go:81) appears to look for a running old app on the real machine.

## 5. Holds (101)

Primary cause, one per flow (my judgement):

| cause | flows | ids |
|---|---|---|
| runner action or observation list | 49 | 012 014 015 017-019 026 036 038 040 062 073-086 088 096 097 099-101 114-117 119-121 129 142 145-151 155 157 |
| product shape: native service view | 17 | 009 020 022-024 029-032 053 123 154 159-163 |
| test material or environment | 14 | 041 054 057 058 070 087 091 093 095 122 131 136 152 153 |
| safety rules | 13 | 021 025 027 028 090 092 103 112 124-128 |
| document silent on label, key or way | 8 | 035 044 045 047 133-135 143 |

Per missing item, from the generator's reasons (a flow can need several; "alone" = nothing else missing):

| missing | held flows | alone |
|---|---|---|
| action other | 37 | 13 |
| action hover | 36 | 16 |
| observation other | 31 | 5 |
| action service_page_action | 16 | 1 |
| observation service_page_shows | 15 | 2 |
| observation system | 9 | 1 |
| action sign_in | 5 | 0 |
| action resize_window | 5 | 1 |
| needs/other text | 4 | 0 |
| action system_setting, observation sound, observation other_window | 3 each | 0 |
| action network_off, observation external_browser | 2 each | 1 each |
| action minimize_window, media_key, double_click | 1 each | 0 |

Fewest additions: (1) hover; (2) keyboard focus on a target (012, 015; the runtime already has `FocusByTab`); (3) read and press inside a service view (unlocks 009, 020, 053 alone and most of the per-service set, minus sign-in); (4) network off (036), window resize (119), captured browser links (062). No runner change needed for some: 085 and 086 could use the existing `window_at_least`; 134, 135 and 044 need named targets, not a new action. Binder note: mini size is entered by a button, so 114-117 may need rewriting, not a resize action.

## 6. Behaviour the old suite protects that no design document states

Searched bench/blind-qa-20270102/blind-docs by text; other repository documents were not read.

- First run: the three links, nothing to accept, no recorded acceptance, not shown twice.
- Another app's settings file is not rewritten; former-name data, sign-ins and sign-outs carry over.
- YouTube Music as a source (01-ARCHITECTURE.md:11 omits it); the shared Google profile is allowed by design (01:130) but not named.
- Mini button, its state, remembered corner and size, size limits.
- Torrentio setup screen; Configure refusing http and names in addresses.
- Torrent cache deleted on stop; player saying a stream is peer-to-peer.
- Film still plays inside the app after a service was open.
- Episode watched marks; finished latest episode stays off Continue watching.
- Add-on text cleaning; refusals not repeating secret addresses (01:213 covers logs only); sign-in without a key store.
- Check now answering (UX-106 unresolved); Legal and About settings sections.

## Counts

- Flows: 38 executable, 101 held, 17 unresolved, 5 unbound, 2 pending.
- Old user-facing behaviours: 61 = 5 complete, 8 partial, 16 held, 1 conflicting, 31 absent.
- Executable flows: 4 expected to fail, 22 weak, 12 adequate.
- Held by primary cause: 49 runner, 17 product shape, 14 test material, 13 safety, 8 document.

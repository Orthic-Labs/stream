# Stream: what the user can do

Generated from `flows.json`. Edit that file, not this one.

| Requirement | Says | Source | Flows |
|---|---|---|---|
| REQ-MINI-1 | At mini size there is no title bar. | docs/OWNER-DECISIONS.md:8 | UX-114 (held), UX-118 (unresolved) |
| REQ-MINI-2 | The way out of mini size, a small maximize button, appears on hover like the player controls and is hidden otherwise. | docs/OWNER-DECISIONS.md:8 | UX-115 (held) |
| REQ-MINI-3 | Hovering at mini size does not resize the video. | docs/OWNER-DECISIONS.md:9 | UX-115 (held) |
| REQ-MINI-4 | Seeking works in the mini player and the video does not get stuck there. | docs/OWNER-DECISIONS.md:11 | UX-116 (held) |
| REQ-MINI-5 | The app never opens at mini size showing the full app; it opens at normal size, or mini with the last playing video. | docs/OWNER-DECISIONS.md:13 | UX-117 (held), UX-118 (unresolved) |
| REQ-SEEK-1 | Seeking works on every service. | docs/OWNER-DECISIONS.md:12 | UX-029 (held), UX-080 (held), UX-082 (held), UX-116 (held), UX-159 (held), UX-160 (held), UX-161 (held), UX-162 (held), UX-163 (held) |
| REQ-SIGNIN-1 | A service's sign-in window closes by itself once it has signed the user in. | docs/OWNER-DECISIONS.md:10 | UX-027 (held) |
| REQ-SIGNIN-2 | The user signs in by hand on the service's own page with their own account and stays signed in after quitting and reopening. | docs/02-IMPLEMENTATION-GUIDE.md:83 | UX-028 (held), UX-124 (held) |
| REQ-LOOK-1 | The app has one dark theme. | docs/DESIGN.md:7 | UX-016 (executable) |
| REQ-LOOK-2 | Titles use Instrument Serif and the interface Inter. | docs/DESIGN.md:7 | UX-016 (executable), UX-146 (held) |
| REQ-LOOK-3 | Press targets are 44 px. | docs/DESIGN.md:7 | none: No observation in the format measures the size of a control. |
| REQ-LOOK-4 | Movement stops when the system asks for reduced motion. | docs/DESIGN.md:7 | UX-019 (held) |
| REQ-BAR-1 | The title bar shows one icon per source, the site's own icon in its own shape. | docs/DESIGN.md:11 | UX-016 (executable) |
| REQ-BAR-2 | Letters in a tile stand in for an icon until it loads. | docs/DESIGN.md:11 | UX-018 (held) |
| REQ-BAR-3 | The open source is a tab joined to the page, with its icon in colour and its name. | docs/DESIGN.md:12 | UX-003 (executable), UX-004 (executable), UX-005 (executable), UX-006 (executable), UX-007 (executable), UX-008 (executable), UX-010 (executable), UX-016 (executable) |
| REQ-BAR-4 | The tab takes the page colour: near-black for Stremio, dark for a service, white for YouTube and Apple TV in system light mode. | docs/DESIGN.md:12 | UX-016 (executable), UX-017 (held), UX-147 (held), UX-148 (held) |
| REQ-BAR-5 | Other sources are grey icons; one under the pointer or keyboard focus opens into a tab with colour and name, and closes when left. | docs/DESIGN.md:13 | UX-014 (held), UX-015 (held), UX-016 (executable), UX-149 (held) |
| REQ-BAR-6 | Every icon and name sits on the bar's centre line and there is no "playing" dot. | docs/DESIGN.md:13 | UX-016 (executable) |
| REQ-BAR-7 | Ctrl or Command with 1 to 9 goes to a source. | docs/DESIGN.md:14 | UX-011 (executable), UX-012 (held) |
| REQ-BAR-8 | Sources are reordered by dragging, or by Alt and an arrow key, and the order is kept. | docs/DESIGN.md:14 | UX-012 (held), UX-013 (executable) |
| REQ-BAR-9 | App shortcuts work while a service page has the keyboard focus. | docs/02-IMPLEMENTATION-GUIDE.md:139 | UX-020 (held) |
| REQ-SW-1 | Leaving a source stops it: a service page is paused and held paused. | docs/DESIGN.md:18 | UX-021 (held), UX-100 (held), UX-128 (held) |
| REQ-SW-2 | The last three service pages are kept loaded for as long as Stream is open, so coming back is instant and where the user was. | docs/DESIGN.md:18 | UX-022 (held), UX-024 (held), UX-123 (held), UX-124 (held) |
| REQ-SW-3 | Leaving the player stops it and saves its place. | docs/DESIGN.md:18 | UX-040 (held), UX-099 (held), UX-100 (held) |
| REQ-SW-4 | Minimising the window stops nothing. | docs/DESIGN.md:18 | UX-025 (held) |
| REQ-SW-5 | The system's media keys act on whatever is showing. | docs/DESIGN.md:18 | UX-026 (held) |
| REQ-SW-6 | There is no flash of the old service over the new one when switching. | docs/02-IMPLEMENTATION-GUIDE.md:152 | UX-023 (held) |
| REQ-SVC-1 | Netflix, Prime Video, JioHotstar, Apple TV, YouTube and SoundCloud open inside the one window, each on its own website. | docs/01-ARCHITECTURE.md:11 | UX-003 (executable), UX-004 (executable), UX-005 (executable), UX-006 (executable), UX-007 (executable), UX-008 (executable), UX-009 (held), UX-010 (executable) |
| REQ-SVC-2 | A top-level navigation off the allowed sites leaves for the system browser. | docs/02-IMPLEMENTATION-GUIDE.md:81 | UX-030 (held) |
| REQ-SVC-3 | Downloads and permission prompts from service pages are denied. | docs/02-IMPLEMENTATION-GUIDE.md:141 | UX-031 (held) |
| REQ-SVC-4 | A page's full screen fills the screen and Escape restores the app around it. | docs/02-IMPLEMENTATION-GUIDE.md:154 | UX-032 (held) |
| REQ-SVC-5 | The user can reset one service's profile and is asked to confirm first. | docs/02-IMPLEMENTATION-GUIDE.md:142 | UX-033 (unbound), UX-127 (held) |
| REQ-SVC-6 | Navigation controls for a service: back, forward, reload, home, open in the browser, close. | docs/02-IMPLEMENTATION-GUIDE.md:227 | UX-034 (unresolved) |
| REQ-SVC-7 | A command palette and toasts can be shown above a service page. | docs/05-RIGHTKIT-INTEGRATION.md:102 | UX-035 (held) |
| REQ-SVC-8 | If opening a service fails, nothing else changes and the error is shown. | docs/01-ARCHITECTURE.md:116 | UX-036 (held) |
| REQ-SVC-9 | Sign-in popups open as separate windows, at most three per service. | docs/01-ARCHITECTURE.md:141 | none: No document says what the user sees when a fourth popup is asked for. |
| REQ-HOME-1 | Home shows the newest saved place, then next episodes, then moods, then shelves, in that order. | docs/DESIGN.md:24 | UX-040 (held), UX-041 (held) |
| REQ-HOME-2 | A mood filters what is loaded. | docs/DESIGN.md:24 | UX-038 (held) |
| REQ-HOME-3 | With no history Home opens on a popular title. | docs/DESIGN.md:24 | UX-001 (unresolved), UX-002 (executable) |
| REQ-HOME-4 | There is no "Not in English" mood. | docs/DESIGN.md:44 | UX-039 (executable) |
| REQ-HOME-5 | Home rows for Recently Opened and Watchlist; recently opened service pages are called "opened", never "watched". | docs/02-IMPLEMENTATION-GUIDE.md:197 | UX-042 (unresolved) |
| REQ-DISC-1 | Discover filters by type, order and genre. | docs/DESIGN.md:25 | UX-043 (executable), UX-044 (held), UX-045 (held), UX-134 (held) |
| REQ-DISC-2 | An order comes from the add-on's own list when it has one; otherwise what has loaded is sorted and the summary says so. | docs/DESIGN.md:25 | UX-047 (held), UX-135 (held) |
| REQ-DISC-3 | The chosen order is remembered per type. | docs/DESIGN.md:25 | UX-045 (held) |
| REQ-DISC-4 | Back keeps the place in Discover. | docs/DESIGN.md:25 | UX-046 (unbound) |
| REQ-CAL-1 | Calendar shows followed series' episodes: the past week and what is scheduled. | docs/DESIGN.md:26 | UX-048 (executable), UX-049 (unresolved), UX-133 (held) |
| REQ-SEARCH-1 | The user can search the add-ons for titles. | docs/README.md:14 | UX-050 (executable), UX-051 (unresolved) |
| REQ-SEARCH-2 | Without a TMDB key the title page offers a search in each service; it opens that service's own search for the title. | docs/DESIGN.md:46 | UX-052 (executable), UX-053 (held), UX-137 (executable), UX-138 (executable), UX-139 (executable), UX-140 (executable), UX-141 (executable) |
| REQ-SEARCH-3 | With a TMDB key the title page shows which services carry the title and opens it there. | docs/DESIGN.md:46 | UX-054 (held) |
| REQ-TITLE-1 | A series title page opens on the due episode. | docs/DESIGN.md:27 | UX-059 (unresolved), UX-060 (unresolved) |
| REQ-TITLE-2 | The title page has one play button. | docs/DESIGN.md:27 | UX-055 (executable), UX-073 (held) |
| REQ-TITLE-3 | Quality tiles show only for qualities that have a source. | docs/DESIGN.md:27 | UX-055 (executable) |
| REQ-TITLE-4 | "How was this picked?" explains the choice and lists every source. | docs/DESIGN.md:27 | UX-056 (executable), UX-072 (unbound) |
| REQ-TITLE-5 | The title page shows the score and a button that opens IMDb reviews in the browser. | docs/DESIGN.md:43 | UX-061 (executable), UX-062 (held) |
| REQ-TITLE-6 | Trailers play through YouTube's player and can be turned off in Settings. | docs/PRIVACY_NOTICE.md:34 | UX-107 (executable), UX-108 (executable) |
| REQ-TITLE-7 | The user can keep a watchlist, kept in Stream's own data. | docs/PRIVACY_NOTICE.md:20 | UX-063 (executable), UX-132 (executable) |
| REQ-TITLE-8 | Titles carry watched marks, kept in Stream's own data. | docs/PRIVACY_NOTICE.md:20 | UX-064 (unresolved) |
| REQ-PLAY-1 | Films from add-ons play inside Stream in its own mpv player. | docs/README.md:14 | UX-037 (unresolved), UX-072 (unbound), UX-073 (held) |
| REQ-PLAY-2 | The title is above the picture, controls under it and panels beside it; nothing is drawn over the video. | docs/DESIGN.md:28 | UX-074 (held) |
| REQ-PLAY-3 | Title, controls and panels hide after 3 s, and the cursor with them. | docs/DESIGN.md:28 | UX-075 (held), UX-076 (held) |
| REQ-PLAY-4 | All stream add-ons are asked at once and the same torrent from two add-ons is one source. | docs/DESIGN.md:32 | UX-057 (held) |
| REQ-PLAY-5 | Cinema recordings and torrents nobody shares go last. | docs/DESIGN.md:32 | UX-058 (held) |
| REQ-PLAY-6 | When a source fails the next one takes over at the same second. | docs/DESIGN.md:32 | UX-090 (held), UX-091 (held), UX-094 (unresolved) |
| REQ-PLAY-7 | A source silent for 25 s (60 s for a torrent) is replaced by the next. | docs/DESIGN.md:32 | UX-091 (held), UX-092 (held) |
| REQ-PLAY-8 | Sources are switched automatically at most four times. | docs/DESIGN.md:32 | UX-093 (held), UX-094 (unresolved) |
| REQ-PLAY-9 | One source starts and the others stand by. | docs/DESIGN.md:47 | none: The user sees nothing of sources standing by; it can only be observed in torrent traffic. |
| REQ-PLAY-10 | Audio and subtitle language are chosen in the player. | docs/DESIGN.md:48 | UX-088 (held), UX-136 (held) |
| REQ-PLAY-11 | The audio and subtitle language is kept per series (not built). | docs/DESIGN.md:48 | UX-089 (pending) |
| REQ-PLAY-12 | A stream the player cannot play says why; an external link opens in the matching service or browser. | docs/02-IMPLEMENTATION-GUIDE.md:166 | UX-095 (held), UX-131 (held) |
| REQ-PLAY-13 | If the player helper dies the app survives and starts it again on the next play. | docs/02-IMPLEMENTATION-GUIDE.md:101 | UX-096 (held) |
| REQ-PLAY-14 | Playback pauses when the computer sleeps, recovers on resume, and the computer is kept awake while playing. | docs/02-IMPLEMENTATION-GUIDE.md:179 | UX-097 (held), UX-142 (held) |
| REQ-PLAY-15 | Local files play in Stream. | docs/02-IMPLEMENTATION-GUIDE.md:171 | UX-098 (unresolved) |
| REQ-PLAY-16 | The place is saved at pause, seek, stop and every 15 s, and playing the title again carries on from it, also after reopening. | docs/02-IMPLEMENTATION-GUIDE.md:180 | UX-040 (held), UX-099 (held), UX-101 (held), UX-129 (held), UX-130 (unresolved) |
| REQ-PLAY-17 | When mpv is missing or fails, a local file plays as a compatibility copy and the app says so. | docs/02-IMPLEMENTATION-GUIDE.md:181 | UX-098 (unresolved) |
| REQ-KEY-1 | Space or K plays and pauses. | docs/DESIGN.md:36 | UX-077 (held), UX-078 (held) |
| REQ-KEY-2 | Left goes back 10 s, Right forward 30 s. | docs/DESIGN.md:36 | UX-080 (held), UX-081 (held) |
| REQ-KEY-3 | Up and Down change the volume; M mutes. | docs/DESIGN.md:36 | UX-083 (held), UX-084 (held), UX-145 (held) |
| REQ-KEY-4 | F is full screen and Esc leaves it. | docs/DESIGN.md:36 | UX-085 (held) |
| REQ-KEY-5 | N goes to the next episode and S skips the intro. | docs/DESIGN.md:36 | UX-087 (held), UX-150 (held) |
| REQ-KEY-6 | A click on the picture pauses; a double click is full screen. | docs/DESIGN.md:36 | UX-079 (held), UX-086 (held) |
| REQ-KEY-7 | Skip intro is offered when the file marks its intro as a chapter. | docs/DESIGN.md:49 | UX-087 (held), UX-150 (held) |
| REQ-P2P-1 | A torrent plays only after the user chooses "Allow and play" or allows it in Settings. | docs/PRIVACY_NOTICE.md:42 | UX-102 (executable), UX-103 (held), UX-125 (held), UX-126 (held) |
| REQ-P2P-2 | Before the first torrent a plain warning says it uploads and exposes the IP address. | docs/02-IMPLEMENTATION-GUIDE.md:189 | UX-102 (executable) |
| REQ-P2P-3 | Peer-to-peer is off until allowed and can be turned off in Settings. | docs/PRIVACY_NOTICE.md:44 | UX-104 (executable), UX-126 (held) |
| REQ-ADD-1 | Cinemeta comes with Stream and is there from the first start; no other add-on ships. | docs/PRIVACY_NOTICE.md:29 | UX-065 (executable) |
| REQ-ADD-2 | The user installs an add-on by its address; only then is it used and its lists appear. | docs/PRIVACY_NOTICE.md:30 | UX-037 (unresolved), UX-066 (executable), UX-067 (executable) |
| REQ-ADD-3 | The user can remove an add-on. | docs/02-IMPLEMENTATION-GUIDE.md:240 | UX-068 (executable) |
| REQ-ADD-4 | An add-on address that is not https, or is a loopback, private or link-local address, is refused. | docs/02-IMPLEMENTATION-GUIDE.md:163 | UX-069 (executable), UX-070 (held), UX-071 (unresolved), UX-152 (held), UX-153 (held) |
| REQ-ADD-5 | An add-on address that cannot be fetched is handled with something the user sees. | docs/02-IMPLEMENTATION-GUIDE.md:240 | UX-071 (unresolved) |
| REQ-ACC-1 | Signing in to Stremio brings the account's add-ons and library into Stream; nothing is written back. | docs/PRIVACY_NOTICE.md:39 | UX-112 (held), UX-113 (unresolved) |
| REQ-SET-1 | Update checks run after start and every six hours, can be turned off in Settings under Updates, and then run only on Check now. | docs/PRIVACY_NOTICE.md:10 | UX-105 (executable), UX-106 (unresolved) |
| REQ-SET-2 | Streaming cache size and location are in Settings. | docs/02-IMPLEMENTATION-GUIDE.md:189 | UX-109 (unbound) |
| REQ-SET-3 | A TMDB key and a region can be set. | docs/02-IMPLEMENTATION-GUIDE.md:195 | UX-054 (held) |
| REQ-SET-4 | A source can be hidden from the title bar. | docs/05-RIGHTKIT-INTEGRATION.md:38 | UX-110 (executable), UX-144 (executable) |
| REQ-SET-5 | A start screen can be chosen. | docs/05-RIGHTKIT-INTEGRATION.md:38 | UX-001 (unresolved), UX-111 (unresolved) |
| REQ-SET-6 | Player and server options are in Settings. | docs/05-RIGHTKIT-INTEGRATION.md:38 | none: No document names any player or server option beyond those covered by P2P-3 and SET-2. |
| REQ-WIN-1 | The window keeps its state and only one copy of the app runs. | docs/05-RIGHTKIT-INTEGRATION.md:30 | UX-119 (held), UX-120 (held) |
| REQ-WIN-2 | A tray offers play/pause, the current title and quit. | docs/02-IMPLEMENTATION-GUIDE.md:199 | UX-121 (held) |
| REQ-DATA-1 | When Stream hits an error it writes a report to its crashes folder, keeping the ten newest. | docs/PRIVACY_NOTICE.md:15 | UX-122 (held) |
| REQ-SVC-10 | A service's sign-in popups are closed when the service is. | docs/01-ARCHITECTURE.md:141 | UX-154 (held) |
| REQ-LOOK-5 | IMDb review cards and the number of ratings are not shown. | docs/DESIGN.md:43 | UX-151 (held) |
| REQ-CLI-1 | With the window closed, the command line can browse the catalogue, search and use the watchlist. | docs/05-RIGHTKIT-INTEGRATION.md:118 | UX-155 (held) |
| REQ-CLI-2 | With the window closed, a command that needs a window answers with an explicit GUI_REQUIRED error. | docs/05-RIGHTKIT-INTEGRATION.md:118 | UX-156 (pending) |
| REQ-DEV-1 | Developer tools cannot be opened. | docs/02-IMPLEMENTATION-GUIDE.md:15 | UX-157 (held) |
| REQ-ACC-2 | Stream asks for no account of its own, and no service page is loaded at startup. | docs/01-ARCHITECTURE.md:21 | UX-158 (unbound) |
| REQ-HELP-1 | Shortcut help is available. | docs/05-RIGHTKIT-INTEGRATION.md:31 | UX-143 (held) |

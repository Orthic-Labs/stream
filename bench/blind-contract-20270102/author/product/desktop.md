# Desktop app (all held: no automated interface in the contract programs)

## Shell and UI (UI-001..008)
One dark theme, bundled fonts, 44 px targets, reduced motion. Title bar with one icon per source, joined active tab,
Ctrl/Cmd 1-9, reorder by drag or Alt+arrow. Screens: Home, Discover, Calendar, Title page, Player.

## Services (HUB-001..008)
Netflix, Prime Video, JioHotstar, Apple TV, YouTube, SoundCloud, YouTube Music, each its own site with its own profile.
One thing plays at a time: leaving pauses and keeps the page loaded; minimising stops nothing; media keys follow what shows.
Unsettled: number of loaded pages (HUB-002), background music (HUB-003).

## Player (PLY-001..009)
mpv: inside the window on Windows, separate window on macOS. Controls beside the picture, hide after 3 s. One source starts,
others stand by; failover after 25 s (60 s torrent) at the same second, at most four times. Typed commands only; files only
through the native dialog.

## Security (SEC-001..007)
Navigation allow-list, no IPC for service pages or popups, downloads and permissions denied, no DevTools, signed releases.

## Operations (OPS-001..005)
Resource budgets are targets from plan 01 s12; plan 04 records the Windows idle-memory target as missed.

Shell commands (IC): `list_services, service_states, open_service, show_home, close_service, service_action,
search_service, open_externally, reset_service_profile, set_immersive, player_*, stream_consent`. Events
`service-states`, `player-state`. The code registers further commands (mini mode, add-on configuration, navigation policy,
window buttons, updates) and no `set_immersive`; these are evidence of existence, not requirements.

# Engine and headless CLI

`stream-engine [--stdio] | contract | <command words> [--input <json>]`. Failure: `{"error":{code,message}}`, non-zero exit.
Command table: `docs/IMPLEMENTATION-CONTRACT.md` lines 23-51.

## Local library (WL, HIS, PRG, WCH, PRV)
Watchlist keyed by id; history of opened https pages (stripped, never "watched"); positions with resume; 95% counts as
watched, once; watched marks drop the saved position. All stays in the app's data folder.

## Add-ons and catalogues (ADD, CAT)
Cinemeta by default, nothing else ships. Only public https `.../manifest.json`; private, loopback, link-local refused.
A failing add-on labels its row. Streams are opaque candidate ids; the UI never sees a URL before playback.

## Account and TMDB (ACC, TMD)
Optional Stremio sign-in (password not stored; session key only in the OS store, else this run only). Optional TMDB key,
off by default, OS store only.

## Testable interface used by the cases
`stream-dev --qa-engine <folder>`: folder named `stream-qa-engine-*`, directly in the temp folder, holding
`.stream-qa-engine`; data goes to `<folder>/data`; no credential store. Cases set TEMP and TMP to `${tmp}/t`.
`stream-engine` itself is used only for `contract`, which opens no store.
Network is avoided by seeding `data/stremio/installed_addons.json` so Cinemeta is never fetched.

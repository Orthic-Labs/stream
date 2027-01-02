# What the test environment offers

Facts about the environment, not about expected behaviour.

- A brand-new test profile for each flow. Nobody is signed in anywhere. No TMDB key. Internet access works.
- The computer must stay silent. A flow that plays a film must first play the source named `Silent` and mute it with a documented key, before it plays any other source in the same run.
- No torrent may be started, no account signed in, nothing bought or posted. A flow that needs one is written anyway with the `other` action naming it, and is held.
- One public test add-on can be installed by its address:
  `https://raw.githubusercontent.com/Orthic-Labs/stream/c2cc48655796a3a8df4bcbbc5c9c719be8ba072a/qa-e2e/addon/manifest.json`
  It is called `PlayRight QA`. It offers one list, `QA film`, with one film, `Big Buck Bunny` (2008, about 9 min 56 s). The film has four sources, in this order:
  1. `Silent`: "10 seconds, no audio track", works, 10 s long
  2. `Direct`: "720p from the Internet Archive", works, full length, has sound
  3. `Torrent`: "WebTorrent's seed", a torrent
  4. `Dead`: "A link that answers 404", fails at once
- Stremio's public Cinemeta add-on is reachable and lists real films and series.
- An address that serves nothing, for failure flows: `https://raw.githubusercontent.com/Orthic-Labs/stream/main/no-such-addon/manifest.json`

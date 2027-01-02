import json

R = 'D:/scratch/stream-qa-blind/ui/'
A = 'src/App.tsx'
D = 'src/views/Detail.tsx'
V = 'src/views/Discover.tsx'
AD = 'src/views/Addons.tsx'
S = 'src/views/AppSettings.tsx'
DS = 'blind/docs/DESIGN.md'
PN = 'blind/docs/PRIVACY_NOTICE.md'

F = [
    (1, A, 'void setPref("providers.order", ids).catch', 'void setPref("providers.order", ids.length > 1 ? order : ids).catch',
     'Dragging or Alt+arrow on a title-bar source snaps back; the new order is not kept.', DS + ':14'),
    (2, A, 'void hub.action(id, "home").catch', 'void hub.action(id, "reload").catch',
     'Clicking the source already showing reloads the page instead of going to the service home.', 'none'),
    (3, A, 'route.kind in PAGE_NAME) setTrail([route]);', 'route.kind in PAGE_NAME) setTrail([{ kind: "home" }]);',
     'Back on a title opened from Discover, Calendar, Search or Library says Home and goes Home.', 'none'),
    (1, V, 'localStorage.setItem(`${SORT_KEY}.${kind}`, s);', 'localStorage.setItem(SORT_KEY, s);',
     'The chosen Discover order is forgotten after switching type (or restart).', DS + ':25'),
    (2, 'src/views/Calendar.tsx', '.filter((e) => e.at > now - 7 * DAY)', '.filter((e) => e.at > now - DAY)',
     'Calendar drops the past week; only the last day and upcoming episodes show.', DS + ':26'),
    (1, 'src/views/Search.tsx', 'kind === "all" || m.type === kind', 'kind !== "movie" || m.type === kind',
     'The Series filter in search still shows films.', 'none'),
    (2, D, 'choice, resume, first })', 'choice, resume: first ? resume : null, first })',
     'The main Resume/Play button starts a partly watched title from the beginning.', 'README'),
    (1, D, 'void setPref("playback.quality", t.tier)', 'void setPref("playback.quality", t.tier === "auto" ? choice : t.tier)',
     'After picking a quality, the "best for this screen" tile cannot be selected again.', 'none'),
    (3, D, '.map((name) => ({ name, items:', '.slice(0, 1).map((name) => ({ name, items:',
     '"Show all N sources" lists only the first add-on\'s sources.', DS + ':27'),
    (2, D, 'w.some((x) => x.id === props.id)', 'w.some((x) => x.id === props.videoId)',
     'Reopening a title that is in the watchlist shows "+ Watchlist".', 'none'),
    (1, D, 'reviews.current?.scrollIntoView({ behavior: "smooth" })', 'reviews.current?.focus()',
     'The score "Reviews" button does nothing; the page does not move to the ratings section.', 'none'),
    (1, AD, '      setUrl("");\n      await load();', '      setUrl("");',
     'An installed add-on is missing from the list until the page is reopened.', 'none'),
    (2, AD, '    } catch (e) {\n      setError(errorText(e));\n    } finally {', '    } catch (e) {\n      setError("");\n    } finally {',
     'A refused or failed add-on install shows no message.', 'blind/docs/01-ARCHITECTURE.md:162'),
    (3, AD, 'await api.removeAddon(a.transportUrl); await load();', 'await api.removeAddon(a.transportUrl);',
     'A removed add-on stays in the list until the page is reopened.', 'none'),
    (3, D, 'await play(chosen);', 'if (chosen) await play(chosen);',
     '"Allow and play" reached from the main play button closes the dialog but nothing plays.', PN + ':42'),
    (1, A, 'void setPref("updates.check", v).catch', 'void setPref("updates.check", v || on).catch',
     '"Check for updates automatically" cannot be switched off.', 'none'),
    (2, 'src/components/Trailer.tsx', 'return !off && !still;', 'return !off || !still;',
     'Muted trailers still play after the trailers setting is turned off.', PN + ':34'),
    (2, A, 'const next = show ? hidden.filter((x) => x !== id) : [...hidden, id];', 'const next = show ? hidden : [...hidden, id];',
     'A platform turned off cannot be turned back on, though the message says it is back.', 'none'),
    (1, S, 'setP2p(await player.consent(e.target.checked))', 'setP2p(await player.consent(false))',
     'Ticking "Allow torrent-backed streams" stays unticked while the message says allowed.', PN + ':42'),
    (3, 'src/Setup.tsx', '!done.includes("notice") && !done.includes("legal")', '!done.includes("legal")',
     'The first-run notice comes back on every start after it was completed.', 'none'),
]


def read(path):
    with open(path, encoding='utf-8', newline='') as fh:
        return fh.read()


readme = read(R + '../blind/docs/README.md').split('\n')
readme_line = next(k for k, line in enumerate(readme, 1) if 'carry on where you stopped' in line)

out, spans = [], {}
for i, (g, f, o, n, b, d) in enumerate(F, 1):
    t = read(R + f)
    if '\r\n' in t:
        o, n = o.replace('\n', '\r\n'), n.replace('\n', '\r\n')
    assert t.count(o) == 1, (i, o, t.count(o))
    start = t.index(o)
    lines = set(range(t.count('\n', 0, start), t.count('\n', 0, start + len(o)) + 1))
    assert not lines & spans.get(f, set()), ('overlap', i)
    spans.setdefault(f, set()).update(lines)
    if d == 'README':
        d = 'blind/docs/README.md:%d' % readme_line
    out.append(dict(id='F%02d' % i, group=g, file=f, old=o, new=n, behaviour=b, doc=d))

with open('D:/scratch/stream-qa-blind/faults/faults.json', 'w', encoding='utf-8') as fh:
    json.dump(out, fh, indent=1, ensure_ascii=False)
for x in out:
    print(x['id'], 'g%d' % x['group'], x['file'], x['doc'])
print('OK', len(out))

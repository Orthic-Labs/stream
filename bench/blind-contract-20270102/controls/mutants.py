"""Seed independent defects into the product, to see which the frozen suite catches. argv: repo root"""
import os, sys
L = 'crates/rightkit-media-library/src/lib.rs'
H = 'crates/rightkit-stream-server/src/server/http.rs'
A = 'crates/rightkit-stremio/src/addons.rs'
MUTANTS = [
    ('M01 web pages with an Origin are served', 'SRV-003', H, 'contains_key("origin") {\n        return Verdict', 'contains_key("x-origin") {\n        return Verdict'),
    ('M02 any Host is accepted', 'SRV-003', H, '!= Some(expected_host.as_str())', '== Some(expected_host.replace(\'1\', "x").as_str())'),
    ('M03 POST is not refused as a method', 'SRV-002', H, 'head.method != "HEAD" {\n        return Verdict', 'head.method != "HEAD" && head.method != "POST" {\n        return Verdict'),
    ('M04 watched at 50% instead of 95%', 'PRG-003', L, 'position >= duration * self.limits.finished\n', 'position >= duration * self.limits.finished * 0.53\n'),
    ('M05 history oldest first', 'HIS-002', L, 'FROM history ORDER BY opened_at DESC, id DESC LIMIT ?1")\n', 'FROM history ORDER BY opened_at ASC, id ASC LIMIT ?1")\n'),
    ('M06 http pages are recorded', 'HIS-001', L, 'if parsed.scheme() != "https"\n            ||', 'if'),
    ('M07 re-adding loses the poster', 'WL-003', L, 'COALESCE(excluded.poster, watchlist.poster)', 'excluded.poster'),
    ('M08 a play is counted on every save past the end', 'PRG-004', L, ' && !before.is_some_and(|(p, d)| self.finished(p, d))', ' && before.is_none_or(|(p, d)| p >= 0.0 && d >= 0.0)'),
    ('M09 any https address installs as an add-on', 'ADD-003', A, '!url.path().ends_with("/manifest.json")', 'url.path().is_empty()'),
    ('M10 search answers lose requestId', 'CAT-009', 'crates/engine/src/lib.rs', 'out["requestId"] = request_id;', 'out["request"] = request_id;'),
    ('M11 saving a TMDB key without a store reports success', 'TMD-002', L, 'let store = self.credentials.as_ref().ok_or_else(|| {\n            LibraryError::new(\n                "credentials_unavailable",\n                "no credential store on this system",\n            )\n        })?;', 'let Some(store) = self.credentials.as_ref() else {\n            return Ok(self.tmdb_status());\n        };'),
    ('M12 unmarking keeps the watched mark', 'WCH-001', L, '"DELETE FROM watched WHERE media_id = ?1 AND video_id = ?2"', '"DELETE FROM watched WHERE media_id = ?1 AND video_id = ?2 AND 1 = 0"'),
    ('M13 removing from the watchlist does nothing', 'WL-002', L, '"DELETE FROM watchlist WHERE id = ?1"', '"DELETE FROM watchlist WHERE id = ?1 AND 1 = 0"'),
    ('M14 a page address with a user name is recorded', 'HIS-001', L, '            || !parsed.username().is_empty()\n', ''),
    ('M15 the history limit is ignored', 'HIS-002', L, '.unwrap_or(self.limits.history_page).clamp(1, cap) as i64', '.map_or(cap, |n| n.max(cap)) as i64'),
]
root = sys.argv[1]
for name, contract, path, old, new in MUTANTS:
    p = os.path.join(root, path)
    text = open(p, encoding='utf-8', newline='').read()
    if text.count(old) != 1:
        sys.exit(f'{name}: {text.count(old)} matches')
    open(p, 'w', encoding='utf-8', newline='').write(text.replace(old, new))
    print(contract, name)

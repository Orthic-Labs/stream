# User-flow format (`flows.json`)

`flow.schema.json` is the exact shape. The compiler (`uxflow check`) refuses what breaks it. This page is the meaning.

## Parts
- `screens`: every place the user can be. `{id, name, source}`.
- `targets`: every thing the user presses or looks at. `{id, screen, describe}`. Describe it as the user sees it ("the play button on the title page"). Never write a CSS selector, test id, function or file name: someone else matches targets to the app later, and may not change your expectations. `screen: "any"` is for things present on every screen (title bar).
- `blocks`: named lists of steps reused as setup.
- `flows`: one user goal or one failure each.

## A flow
`{id, title, actor, status, kind, goal, provenance[], requirements[], depends_on[], platforms[], start, setup[], steps[], question?, hold?}`
- `id`: `UX-001`, stable for ever.
- `status`: `current` (approved and expected to work now), `pending` (approved, not built yet, or said to be later), `unresolved` (documents conflict or do not say: put the exact question in `question`, no steps).
- `kind`: `main`, `failure`, `recovery` or `boundary`.
- `provenance`: `{file, line, says}` for the input document that states the outcome. `says` is a short quote that occurs on that line. The compiler checks the quote is there.
- `depends_on`: ids of other flows that must be built first. `requirements`: your own ids for the UX requirements covered (`REQ-HOME-1`); list each in `requirements[]` at the top with text and provenance. A requirement with no flow must say why in `uncovered`.
- `start`: `{screen, state}`. Every flow starts as a brand-new user: an empty test profile, nobody signed in, on the screen the app opens on. Use `setup` blocks to get anywhere else through the interface.

## A step
`{"do": {...}, "see": [{...}], "screen": "home"}`. `do` is one user action. `see` is what the user then sees. `screen` is where the user is afterwards, only when it changes. Every flow needs at least one `see` marked `"outcome": true`: the thing the flow exists to prove. The generated test first checks that an outcome is NOT already true before the action, and fails the case if it is. Write `"already": "reason"` only when being true before is correct ("still shown").

### Actions
| action | fields |
|---|---|
| `none` | just look (first step after start) |
| `click` | `target` |
| `type` | `target`, `value` |
| `key` | `value`: `space`, `escape`, `enter`, `f`, `m`, `n`, `left`, `right`, `up`, `down`, `alt+right`, `primary+1` (primary is Ctrl on Windows, Cmd on a Mac) |
| `choose` | `target`, `value`: pick an entry of a list box by its label |
| `drag` | `target`, `to` |
| `scroll` | `target`, `value`: pixels |
| `restart_app` | quit and open again on the same data |
| `remember` | `target`, `value`: a name; keeps the text shown now to compare later |
| `wait` | `value`: seconds |
| `hover`, `double_click`, `media_key`, `native_dialog`, `service_page_action`, `minimize_window`, `resize_window`, `move_window`, `sign_in`, `network_off`, `system_setting`, `other` | not possible for the current runner. Use them when the user really does this. The compiler then holds the flow and names the missing action. Never replace one with a trick. |

### Observations
| check | fields |
|---|---|
| `visible`, `absent` | `target` |
| `count_at_least` | `target`, `value` |
| `text_contains`, `text_is` | `target`, `value` |
| `first_contains` | `target`, `value`: the first of several |
| `value_is` | `target`, `value`: a field or slider |
| `state` | `target`, `value`: `pressed`, `not_pressed`, `checked`, `not_checked`, `selected`, `not_selected`, `focused`, `disabled`, `enabled` |
| `stays_visible`, `stays_absent` | `target`, `for_s` |
| `differs_from`, `same_as` | `target`, `value`: a remembered name |
| `clock_past`, `clock_before` | `target`, `value`: seconds; the first clock in the text (`1:02`) |
| `window_at_least`, `window_at_most` | `value`: `960x560`, in page pixels |
| `picture` | `value`: a yes/no question somebody can answer from a screenshot of the window. The test saves the screenshot; a separate reviewer answers. Never the only outcome of a flow. |
| `video_moving`, `sound`, `service_page_shows`, `window_position`, `external_browser`, `other_window`, `system`, `other` | not possible for the current runner; the flow is held |

`within_s` (default 30) is the longest wait. Take it from the design where the design gives a time.
Be exact: prefer `text_is` or a state over `visible`. An error must be checked by what it tells the user.

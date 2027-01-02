# Contract format (input to a deterministic compiler and Go test generator)

Write `requirements.json`: a JSON array. One object per requirement:

```json
{"id":"SRV-001","title":"","status":"current","provenance":[{"file":"docs/x.md","line":10}],
 "precondition":"","expected":"","negative":[""],"boundaries":[""],"question":"","hold":"","cases":[]}
```

- `id`: `[A-Z]{2,5}-\d{3}`. `status`: `current` | `pending` | `unresolved` (design ambiguous or conflicting; `question` required, no cases).
- `provenance`: design documents or recorded owner decisions. Source code alone is not provenance for an expectation; if only code says it, set `status` `unresolved`.
- `hold`: non-empty when the requirement is approved but no real interface can check it safely; say the exact technical constraint. Then `cases` is `[]`.
- `cases`: `{"id":"SRV-001-P1","kind":"positive|negative|boundary","why":"expected outcome and its source","steps":[...]}`

## Steps
Each step is an object with exactly one key. `${name}` substitutes a variable anywhere in a string. `${tmp}` is an empty per-case folder.

- `{"write":{"path":"${tmp}/a.txt","text":""}}` (or `"base64"`), `{"mkdir":{"path":""}}`
- `{"fixture":{"name":"addon","routes":{"/manifest.json":{"status":200,"headers":{},"body":""}}}}` local HTTP server on 127.0.0.1; sets `${addon}` to its base URL.
- `{"run":{"program":"server|dev|engine","args":[],"env":{},"stdin":"","timeout_s":30,"expect":{...}}}` runs to exit.
- `{"start":{"name":"p","program":"server|dev|engine","args":[],"env":{},"stdin_open":true,"capture_line":{"regex":"port=(\\d+)","var":"port","stream":"stdout|stderr"}}}` background process. With no `capture_line` it just starts.
- `{"send":{"name":"p","line":"{...}","expect":{...}}}` writes one line to stdin, then (if `expect`) reads the next stdout line and checks it. `capture` allowed.
- `{"read":{"name":"p","expect":{...}}}` checks the next stdout line.
- `{"close_stdin":{"name":"p"}}`, `{"wait_exit":{"name":"p","timeout_s":10,"expect":{"exit":0}}}`, `{"kill":{"name":"p"}}`
- `{"http":{"method":"GET","url":"http://127.0.0.1:${port}/x","headers":{},"body":"","expect":{...},"capture":{"var":"json.path"}}}`
- `{"file":{"path":"${tmp}/x","exists":true,"contains":""}}`, `{"sleep_ms":100}`

## expect
Any of: `"exit":0`, `"exit_not":0`, `"status":200`, `"status_in":[401,403]`, `"headers":{"name":"substring"}`, `"contains":["s"]`, `"not_contains":["s"]`, `"matches":"regex"`, `"stderr_contains":["s"]`,
`"json":[{"path":"a.0.b","equals":1}]` with one of `equals`, `contains`, `exists` (bool), `matches`.
`capture` (on `http`, `send`, `read`): variable name to dotted JSON path.

Programs run with a scrubbed environment: profile folders (`APPDATA`, `LOCALAPPDATA`, `USERPROFILE`, `HOME`, `TEMP`) point inside `${tmp}`.

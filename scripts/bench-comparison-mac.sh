#!/usr/bin/env bash
# Benchmarks standing (idle) and operating (active, muted) RAM (RSS MB) & CPU % on macOS
# for Stream vs Prime Video standalone app and isolated single-tab Google Chrome (and Safari
# when not already open by the user). Closes every browser/app it launches before exiting.
set -euo pipefail

OUT_JSON="${1:-/tmp/bench-mac-results.json}"
SETTLE_SEC="${SETTLE_SEC:-10}"
SAMPLE_SEC="${SAMPLE_SEC:-10}"

# Ensure macOS output audio is muted before any playback
osascript -e 'set volume with output muted' 2>/dev/null || true
MUTED="$(osascript -e 'output muted of (get volume settings)' 2>/dev/null || echo unknown)"
echo "MAC_AUDIO_MUTED=$MUTED"
if [[ "$MUTED" != "true" ]]; then
  echo "Refusing to benchmark without confirmed macOS audio mute" >&2
  exit 1
fi

NCORES="$(sysctl -n hw.ncpu)"
TMP_ROWS="$(mktemp /tmp/bench-mac-rows.XXXXXX.jsonl)"
trap 'rm -f "$TMP_ROWS"' EXIT

sample_pids() {
  local pid_cmd="$1"
  local settle="$2"
  local dur="$3"
  sleep "$settle"

  python3 - "$pid_cmd" "$dur" "$NCORES" <<'PY'
import subprocess, sys, time, json

pid_cmd = sys.argv[1]
dur = int(sys.argv[2])
ncores = int(sys.argv[3])

def get_pids():
    out = subprocess.check_output(["bash", "-c", pid_cmd], text=True)
    return sorted({int(x) for x in out.split() if x.isdigit()})

def stats(pids):
    if not pids:
        return (0, 0.0, 0.0)
    out = subprocess.check_output(
        ["ps", "-o", "pid=,rss=,cputime=", "-p", ",".join(map(str, pids))],
        text=True, stderr=subprocess.DEVNULL
    )
    rss_kb = 0
    cpu_sec = 0.0
    cnt = 0
    for line in out.splitlines():
        parts = line.split()
        if len(parts) < 3:
            continue
        cnt += 1
        rss_kb += int(parts[1])
        t = parts[2]
        # format: [D-]HH:MM:SS.xx or MM:SS.xx
        days = 0
        if "-" in t:
            d, t = t.split("-", 1)
            days = int(d)
        segs = t.split(":")
        if len(segs) == 3:
            sec = int(segs[0])*3600 + int(segs[1])*60 + float(segs[2])
        else:
            sec = int(segs[0])*60 + float(segs[1])
        cpu_sec += days*86400 + sec
    return (cnt, rss_kb / 1024.0, cpu_sec)

t0 = time.monotonic()
c0, r0, u0 = stats(get_pids())
rss_samples = [r0]
max_procs = c0
for _ in range(dur):
    time.sleep(1.0)
    ci, ri, _ = stats(get_pids())
    if ci > max_procs:
        max_procs = ci
    rss_samples.append(ri)
c1, r1, u1 = stats(get_pids())
elapsed = max(0.1, time.monotonic() - t0)
cpu_delta = max(0.0, u1 - u0)
print(json.dumps({
    "Procs": max_procs,
    "RssMB": round(sum(rss_samples) / len(rss_samples), 1),
    "CpuCorePct": round((cpu_delta / elapsed) * 100.0, 1),
    "CpuSysPct": round((cpu_delta / (elapsed * ncores)) * 100.0, 2),
}))
PY
}

record_row() {
  local target="$1" service="$2" mode="$3" url="$4" metrics_json="$5"
  python3 - "$target" "$service" "$mode" "$url" "$metrics_json" "$TMP_ROWS" <<'PY'
import json, sys
target, service, mode, url, mjson, path = sys.argv[1:]
m = json.loads(mjson)
row = {
    "Platform": "macOS",
    "Target": target,
    "Service": service,
    "Mode": mode,
    "Url": url,
    **m,
}
with open(path, "a") as f:
    f.write(json.dumps(row) + "\n")
print(f"MEASURED mac | {target:<14} | {service:<14} | {mode:<9} | procs={m['Procs']:2d} | rss={m['RssMB']:6.1f} MB | cpu={m['CpuCorePct']:5.1f}% (1-core) / {m['CpuSysPct']:4.2f}% sys")
PY
}

measure_chrome() {
  local service="$1" mode="$2" url="$3"
  local chrome="/Applications/Google Chrome.app/Contents/MacOS/Google Chrome"
  if [[ ! -x "$chrome" ]]; then
    echo "SKIP Chrome $service ($mode): missing"
    return
  fi
  local prof
  prof="$(mktemp -d /tmp/stream-bench-chrome.XXXXXX)"
  "$chrome" --user-data-dir="$prof" --no-first-run --no-default-browser-check --mute-audio --window-size=1280,800 --new-window "$url" >/dev/null 2>&1 &
  local root_pid=$!
  local pid_cmd="pgrep -f '$prof' || true"
  local metrics
  metrics="$(sample_pids "$pid_cmd" "$SETTLE_SEC" "$SAMPLE_SEC")"
  record_row "Chrome" "$service" "$mode" "$url" "$metrics"
  pkill -f "$prof" 2>/dev/null || true
  kill "$root_pid" 2>/dev/null || true
  sleep 2
  rm -rf "$prof"
}

measure_app() {
  local label="$1" app_path="$2" proc_pat="$3" mode="$4"
  if [[ ! -d "$app_path" ]]; then
    echo "SKIP $label: $app_path not installed"
    return
  fi
  open -g -a "$app_path"
  local pid_cmd="pgrep -f '$proc_pat' || true"
  local metrics
  metrics="$(sample_pids "$pid_cmd" "$((SETTLE_SEC + 4))" "$SAMPLE_SEC")"
  record_row "Standalone App" "$label" "$mode" "$app_path" "$metrics"
  pkill -f "$proc_pat" 2>/dev/null || true
  sleep 2
}

# 1. Prime Video standalone app (standing)
measure_app "Prime Video" "/Applications/Prime Video.app" "Prime Video" "standing"

# 2. Chrome single-tab (standing + operating)
measure_chrome "JioHotstar" "standing" "https://www.hotstar.com/in/home"
measure_chrome "YouTube" "standing" "https://www.youtube.com/"
measure_chrome "YouTube" "operating" "https://www.youtube.com/watch?v=aqz-KE-bpKQ"
measure_chrome "YouTube Music" "standing" "https://music.youtube.com/"
measure_chrome "YouTube Music" "operating" "https://music.youtube.com/watch?v=aqz-KE-bpKQ"

# 3. Stream.app (standing)
if [[ -d "/Applications/Stream.app" ]]; then
  if pgrep -x "stream" >/dev/null 2>&1; then
    echo "SKIP Stream.app: already running"
  else
    open -g -a "/Applications/Stream.app"
    pid_cmd="pgrep -f 'Stream.app|stream-engine|stream-server' || true"
    metrics="$(sample_pids "$pid_cmd" "$SETTLE_SEC" "$SAMPLE_SEC")"
    record_row "Stream" "Home (idle)" "standing" "/Applications/Stream.app" "$metrics"
    pkill -f "Stream.app|stream-engine|stream-server" 2>/dev/null || true
    sleep 2
  fi
fi

# 4. Safari note
if pgrep -x "Safari" >/dev/null 2>&1; then
  echo "NOTE Safari: already running (user session open); skipped to avoid closing user tabs"
fi

python3 - "$TMP_ROWS" "$OUT_JSON" <<'PY'
import json, sys
rows = [json.loads(line) for line in open(sys.argv[1]) if line.strip()]
with open(sys.argv[2], "w") as f:
    json.dump(rows, f, indent=2)
print(f"BENCH_MAC_DONE count={len(rows)} out={sys.argv[2]}")
PY

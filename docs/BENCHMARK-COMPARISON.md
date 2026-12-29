# Stream vs. Standalone Apps & Single-Tab Browsers — Resource Benchmarks

Measured **2026-12-29** on real hardware (audio muted throughout; isolated single-tab browser profiles so existing user sessions stay untouched; every launched app/browser closed after measurement).

- **Reproducible scripts:**
  - Windows: `scripts/bench-comparison-win.ps1`
  - macOS: `scripts/bench-comparison-mac.sh`
- **Definitions:**
  - **Standing (idle):** App or single-tab browser opened to landing/home screen, settled 10 s, sampled 10 s (1 Hz).
  - **Operating (active, muted):** Active video/audio playback (`https://www.youtube.com/watch?v=aqz-KE-bpKQ` / `https://music.youtube.com/watch?v=aqz-KE-bpKQ` / Stream Stremio `libmpv` 596 s playback), settled 10 s, sampled 10 s (1 Hz).
  - **CPU %:** Shown as **1-core %** (`100%` = 1 full logical core) and **system %** (divided by total logical cores: 20 on Dell Windows, 12 on Mac Mini).

---

## 1. Windows 11 (Dell x64, 20 logical cores)

| Target | Service / State | Mode | Procs | Working Set (MB) | Private (MB) | CPU (1-core %) | CPU (sys %) | Notes |
|---|---|---|---:|---:|---:|---:|---:|---|
| **Stream 0.1.16** | Home (idle) | standing | 8 | **518.5** | 672.0 | **0.8%** | 0.04% | Installed `stream.exe` + engine + WebView2 |
| **Stream 0.1.16** | 3 services loaded -> 60 s hidden freeze | operating -> frozen | — | **~300** (post-freeze, −1,495.7 MB WS delta) | — | — | — | From `plan/docs/04-VERIFICATION.md` (`ee9dd5d`) |
| **Standalone App (Store)** | Prime Video | standing | +3 | +92.1 *(delta)* | +58.6 *(delta)* | 35.0% | 1.75% | Edge PWA (`pwahelper.exe`); requires shared Edge host |
| **Standalone App (Store)** | Netflix | standing | +3 | +201.9 *(delta)* | +120.1 *(delta)* | 0.5% | 0.02% | Edge PWA (`pwahelper.exe`); requires shared Edge host |
| **Standalone App (Store)** | SoundCloud | standing | +2 | +49.7 *(delta)* | +19.7 *(delta)* | 0.0% | 0.00% | Edge PWA (`pwahelper.exe`); requires shared Edge host |
| **Microsoft Edge (1 tab)** | JioHotstar | standing | 20 | 1,383.6 | 876.0 | 22.1% | 1.11% | Isolated temp profile (`--user-data-dir`) |
| **Microsoft Edge (1 tab)** | YouTube | standing | 22 | 1,848.7 | 1,233.6 | 117.1% | 5.86% | Isolated temp profile |
| **Microsoft Edge (1 tab)** | YouTube | operating | 20 | 1,582.4 | 1,107.5 | 21.0% | 1.05% | Muted video playback |
| **Microsoft Edge (1 tab)** | YouTube Music | standing | 25 | 1,970.5 | 1,358.0 | 155.6% | 7.78% | Isolated temp profile |
| **Microsoft Edge (1 tab)** | YouTube Music | operating | 22 | 1,736.8 | 1,160.3 | 137.8% | 6.89% | Muted playback |
| **Google Chrome (1 tab)** | JioHotstar | standing | 15 | 968.5 | 552.1 | 67.3% | 3.37% | Isolated temp profile |
| **Google Chrome (1 tab)** | YouTube | standing | 16 | 971.4 | 571.5 | 92.7% | 4.63% | Isolated temp profile |
| **Google Chrome (1 tab)** | YouTube | operating | 16 | 953.2 | 554.9 | 65.8% | 3.29% | Muted video playback |
| **Google Chrome (1 tab)** | YouTube Music | standing | 15 | 1,297.9 | 844.7 | 15.0% | 0.75% | Isolated temp profile |
| **Google Chrome (1 tab)** | YouTube Music | operating | 15 | 1,172.8 | 730.5 | 17.8% | 0.89% | Muted playback |

### Key Windows Takeaways
- **Stream standing (518.5 MB WS, 0.8% 1-core CPU)** uses **~47–60% less RAM than a single-tab Chrome window (969–1,298 MB)** and **~63–74% less RAM than a single-tab Edge window (1,384–1,971 MB)**, with near-zero idle CPU (`0.8%` vs `15–156%` in browsers).
- All three Windows Store apps (`Prime Video`, `Netflix`, `SoundCloud`) are Microsoft Edge PWAs (`pwahelper.exe --app-id=...`) hosted inside `msedge.exe`: they add 50–202 MB per window **on top of** Edge's base browser/GPU host (~1.4 GB when Edge is launched standalone).

---

## 2. macOS (Apple Silicon Mac Mini, 12 logical cores)

| Target | Service / State | Mode | Procs | RSS (MB) | CPU (1-core %) | CPU (sys %) | Notes |
|---|---|---|---:|---:|---:|---:|---|
| **Stream 0.1.16** | Core app + engine (live standing) | standing | 2 (+WebKit) | **56.7** core (**149** total w/ WebKit) | **0.0%** | 0.00% | `stream` 50.5 MB + `stream-engine` 6.2 MB; total w/ WebKit from `04-VERIFICATION.md` |
| **Standalone App** | Prime Video (`/Applications/Prime Video.app`) | standing | 1 | 213.1 | 0.3% | 0.02% | Native macOS app (Netflix & SoundCloud have no native macOS standalone app) |
| **Google Chrome (1 tab)** | JioHotstar | standing | 15 | 1,746.4 | 14.1% | 1.17% | Isolated temp profile (`--user-data-dir`) |
| **Google Chrome (1 tab)** | YouTube | standing | 15 | 1,768.6 | 8.1% | 0.67% | Isolated temp profile |
| **Google Chrome (1 tab)** | YouTube | operating | 15 | 1,981.4 | 7.6% | 0.63% | Muted video playback |
| **Google Chrome (1 tab)** | YouTube Music | standing | 14 | 1,614.3 | 12.5% | 1.04% | Isolated temp profile |
| **Google Chrome (1 tab)** | YouTube Music | operating | 14 | 1,482.1 | 7.6% | 0.63% | Muted playback |
| **Safari (1 tab)** | JioHotstar / YouTube / YouTube Music | — | — | *not run* | — | — | Blocked: personal Safari session was open on Mac (`4` WebContent procs); skipped to avoid closing user tabs |

### Key macOS Takeaways
- **Stream standing (149 MB total / 56.7 MB core, 0.0% CPU)** uses **~91% less RAM than a single-tab Chrome window (1,614–1,981 MB)** and **~30% less RAM than native `Prime Video.app` (213.1 MB)** while hosting all services + Stremio/libmpv in one app.
- Netflix and SoundCloud do not ship native macOS standalone apps (web-only on macOS).
- Safari single-tab measurements are marked **not run** because the user's personal Safari session was active; re-run `scripts/bench-comparison-mac.sh` when Safari is closed to fill those rows.

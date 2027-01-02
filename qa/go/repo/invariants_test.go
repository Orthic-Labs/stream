// Package repo guards Stream's past breakages by reading the checked-out files:
// version and manifest drift, Tauri capability and CSP leaks, platform config
// regressions (NSIS hooks, macOS overlay titlebar, LGPL libmpv), GPL mpv coming
// back, multi-webview get_webview_window pitfalls, the zero-unsafe boundary and
// the fullscreen/titlebar CSS rules.
package repo

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"
)

// repoPath resolves a slash path from the repo root; the package dir is qa/go/repo.
func repoPath(rel string) string {
	return filepath.Join("..", "..", "..", filepath.FromSlash(rel))
}

func readText(t *testing.T, rel string) string {
	t.Helper()
	data, err := os.ReadFile(repoPath(rel))
	if err != nil {
		t.Fatalf("failed to read %s: %v", rel, err)
	}
	return string(data)
}

func readJSON(t *testing.T, rel string) any {
	t.Helper()
	var value any
	if err := json.Unmarshal([]byte(readText(t, rel)), &value); err != nil {
		t.Fatalf("invalid JSON in %s: %v", rel, err)
	}
	return value
}

// at walks object keys; a missing key or a non-object yields nil.
func at(value any, keys ...string) any {
	for _, key := range keys {
		object, _ := value.(map[string]any)
		value = object[key]
	}
	return value
}

// stringsIn returns the string members of a JSON array, and whether it is one.
func stringsIn(value any) ([]string, bool) {
	array, ok := value.([]any)
	var out []string
	for _, item := range array {
		if s, isString := item.(string); isString {
			out = append(out, s)
		}
	}
	return out, ok
}

func cargoPackageVersion(t *testing.T, rel string) string {
	t.Helper()
	inPackage := false
	for _, line := range strings.Split(readText(t, rel), "\n") {
		line = strings.TrimSpace(line)
		if strings.HasPrefix(line, "[") {
			inPackage = line == "[package]"
			continue
		}
		if !inPackage {
			continue
		}
		if rest, ok := strings.CutPrefix(line, "version"); ok {
			if value, ok := strings.CutPrefix(strings.TrimSpace(rest), "="); ok {
				return strings.Trim(strings.TrimSpace(value), `"`)
			}
		}
	}
	t.Fatalf("no [package] version found in %s", rel)
	return ""
}

func TestAllManifestsShareOneVersion(t *testing.T) {
	version, ok := at(readJSON(t, "package.json"), "version").(string)
	if !ok {
		t.Fatal("package.json missing version")
	}
	if got, ok := at(readJSON(t, "src-tauri/tauri.conf.json"), "version").(string); !ok || got != version {
		t.Errorf("tauri.conf.json version drifted from package.json: %q != %q", got, version)
	}
	for _, manifest := range []string{
		"src-tauri/Cargo.toml",
		"crates/engine/Cargo.toml",
		"crates/protocol/Cargo.toml",
		"crates/stream-server/Cargo.toml",
	} {
		if got := cargoPackageVersion(t, manifest); got != version {
			t.Errorf("%s version drifted from package.json: %q != %q", manifest, got, version)
		}
	}
}

func TestTauriCapabilitiesGrantOnlyTheMainWindow(t *testing.T) {
	const dir = "src-tauri/capabilities"
	entries, err := os.ReadDir(repoPath(dir))
	if err != nil {
		t.Fatalf("read capabilities dir: %v", err)
	}
	found := 0
	for _, entry := range entries {
		if filepath.Ext(entry.Name()) != ".json" {
			continue
		}
		found++
		rel := dir + "/" + entry.Name()
		windows, ok := at(readJSON(t, rel), "windows").([]any)
		if !ok {
			t.Errorf("%s missing windows array", rel)
			continue
		}
		if names, _ := stringsIn(windows); !slices.Equal(names, []string{"main"}) {
			t.Errorf(`%s must grant IPC only to ["main"], never wildcards or service views: %q`, rel, names)
		}
	}
	if found == 0 {
		t.Error("at least one capability file must exist")
	}
}

func TestTauriCSPBlocksFramingAndUnsafeEval(t *testing.T) {
	conf := readJSON(t, "src-tauri/tauri.conf.json")
	csp, ok := at(conf, "app", "security", "csp").(string)
	if !ok {
		t.Fatal("tauri.conf.json missing csp")
	}
	if !strings.Contains(csp, "frame-ancestors 'none'") {
		t.Error("CSP must deny framing")
	}
	if strings.Contains(csp, "unsafe-eval") {
		t.Error("CSP must never allow unsafe-eval")
	}
	if at(conf, "bundle", "macOS", "minimumSystemVersion") != "15.0" {
		t.Error("tauri.conf.json minimumSystemVersion must stay 15.0")
	}
}

func TestPlatformTauriConfigsPreserveInstallerOverlayAndLGPLLibmpv(t *testing.T) {
	win := readJSON(t, "src-tauri/tauri.windows.conf.json")
	nsis := at(win, "bundle", "windows", "nsis")
	if at(nsis, "template") != nil {
		t.Error("right-package supplies the installer template; the app must not name another one")
	}
	if at(nsis, "installerHooks") != "windows/hooks.nsi" {
		t.Error("Windows nsis.installerHooks must be windows/hooks.nsi")
	}
	if !strings.Contains(readText(t, "src-tauri/windows/hooks.nsi"), `!include "$%RIGHT_PACKAGE_TEMPLATES%\nsis-app-hooks.nsh"`) {
		t.Error("Windows NSIS hooks must keep the shared install rules, which stop the running app")
	}
	if at(win, "bundle", "resources", "binaries/libmpv/*.dll") != "./" {
		t.Error("Windows bundle must stage LGPL libmpv DLLs beside stream.exe")
	}
	bins, ok := stringsIn(at(win, "bundle", "externalBin"))
	if !ok {
		t.Error("Windows externalBin missing")
	}
	for _, bin := range bins {
		if strings.Contains(bin, "mpv") {
			t.Errorf("GPL mpv must not appear in Windows externalBin: %s", bin)
		}
	}

	mac := readJSON(t, "src-tauri/tauri.macos.conf.json")
	windows, _ := at(mac, "app", "windows").([]any)
	if len(windows) == 0 {
		t.Fatal("tauri.macos.conf.json declares no window")
	}
	if at(windows[0], "titleBarStyle") != "Overlay" {
		t.Error("macOS titleBarStyle must be Overlay")
	}
	if at(windows[0], "hiddenTitle") != true {
		t.Error("macOS hiddenTitle must be true")
	}
	if _, ok := at(windows[0], "trafficLightPosition", "x").(float64); !ok {
		t.Error("macOS trafficLightPosition.x must be a number")
	}
	if at(mac, "bundle", "macOS", "minimumSystemVersion") != "15.0" {
		t.Error("tauri.macos.conf.json minimumSystemVersion must be 15.0")
	}
	frameworks, ok := stringsIn(at(mac, "bundle", "macOS", "frameworks"))
	if !ok {
		t.Fatal("macOS frameworks missing")
	}
	stageScript := readText(t, "scripts/stage-libmpv.mjs")
	for _, dylib := range []string{
		"libmpv.2.dylib",
		"libavcodec.63.dylib",
		"libavdevice.63.dylib",
		"libavfilter.12.dylib",
		"libavformat.63.dylib",
		"libavutil.61.dylib",
		"libswresample.7.dylib",
		"libswscale.10.dylib",
	} {
		if expected := "binaries/libmpv/" + dylib; !slices.Contains(frameworks, expected) {
			t.Errorf("tauri.macos.conf.json missing framework %s", expected)
		}
		if !strings.Contains(stageScript, dylib) {
			t.Errorf("scripts/stage-libmpv.mjs missing %s", dylib)
		}
	}
}

func TestNoGPLMpvArtifactsOrConfigRemain(t *testing.T) {
	for _, removed := range []string{
		"assets/mpv/LICENSE.GPL",
		"scripts/stage-mpv.mjs",
		"src-tauri/mpv.entitlements.plist",
	} {
		if _, err := os.Stat(repoPath(removed)); !errors.Is(err, fs.ErrNotExist) {
			t.Errorf("legacy GPL %s must stay removed (stat: %v)", removed, err)
		}
	}
	if info, err := os.Stat(repoPath("assets/mpv/LICENSE.LGPL")); err != nil || !info.Mode().IsRegular() {
		t.Error("assets/mpv/LICENSE.LGPL must exist")
	}

	releaseConfig := readText(t, "right-package.json")
	for _, forbidden := range []string{"mpv.exe", "mpv.app", "LICENSE.GPL", "mpv.entitlements.plist"} {
		if strings.Contains(releaseConfig, forbidden) {
			t.Errorf("right-package.json must not reference legacy GPL artifact %s", forbidden)
		}
	}
}

func TestGateTOMLCoversTheFrontend(t *testing.T) {
	gate := readText(t, ".gate.toml")
	for _, required := range []string{
		"index.html",
		"legal",
		"package.json",
		"pnpm-lock.yaml",
		"src",
		"tsconfig.json",
		"vite.config.ts",
		"scripts/stage-libmpv.mjs",
	} {
		if !strings.Contains(gate, required) {
			t.Errorf(".gate.toml must track %s so edits invalidate cached builds", required)
		}
	}
}

func TestStreamHasZeroUnsafeAndZeroStrayGetWebviewWindow(t *testing.T) {
	if ffi, ok := at(readJSON(t, "rightkit-lint.json"), "ffi").([]any); !ok || len(ffi) != 0 {
		t.Error("stream must keep zero FFI crates in rightkit-lint.json")
	}

	scanned := 0
	for _, dir := range []string{
		"src-tauri/src",
		"crates/engine/src",
		"crates/protocol/src",
		"crates/stream-server/src",
	} {
		entries, err := os.ReadDir(repoPath(dir))
		if err != nil {
			t.Fatalf("read %s: %v", dir, err)
		}
		for _, entry := range entries {
			if filepath.Ext(entry.Name()) != ".rs" {
				continue
			}
			scanned++
			rel := dir + "/" + entry.Name()
			text := readText(t, rel)
			if strings.Contains(text, "unsafe {") {
				t.Errorf("%s must not contain unsafe blocks (FFI belongs in RightKit)", rel)
			}
			if entry.Name() != "window.rs" && strings.Contains(text, "get_webview_window(") {
				t.Errorf("%s must use get_window(MAIN) instead of get_webview_window(MAIN) when service child views exist", rel)
			}
		}
	}
	if scanned == 0 {
		t.Error("no Rust sources scanned")
	}
}

func TestFullscreenAndTitlebarCSSInvariantsHold(t *testing.T) {
	css := readText(t, "src/styles.css")
	if !strings.Contains(css, ".pr-full .rk-top { display: none; }") {
		t.Error("src/styles.css must hide .rk-top in .pr-full fullscreen mode")
	}
	if !strings.Contains(css, ".pr-providers { min-width: 0; flex-shrink: 1; }") {
		t.Error("src/styles.css must keep .pr-providers shrinkable so window controls stay visible")
	}
}

func TestShippedAppHasZeroQADepsAndDevEntryIsNeverShipped(t *testing.T) {
	appCargo := readText(t, "src-tauri/Cargo.toml")
	for _, forbidden := range []string{"rightkit-qa-host", "rightkit-qa", "rightkit-control"} {
		if strings.Contains(appCargo, forbidden) {
			t.Errorf("shipped src-tauri/Cargo.toml must not depend on %s", forbidden)
		}
	}

	devCargo := readText(t, "crates/stream-dev/Cargo.toml")
	if !strings.Contains(devCargo, "publish = false") {
		t.Error("stream-dev must stay unpublished")
	}
	if !strings.Contains(devCargo, "rightkit-qa-host") {
		t.Error("stream-dev must depend on rightkit-qa-host")
	}
	if !strings.Contains(readText(t, "crates/stream-dev/windows/app.manifest"), "<longPathAware") {
		t.Error("stream-dev Windows manifest must declare longPathAware for WebView2 CacheStorage paths")
	}

	_, rest, found := strings.Cut(readText(t, ".gate.toml"), "package = [")
	step, _, ends := strings.Cut(rest, "[workspace.stream-dev]")
	if !found || !ends {
		t.Fatal(".gate.toml has no package step before stream-dev")
	}
	if strings.Contains(step, "stream-dev") || strings.Contains(readText(t, "right-package.json"), "stream-dev") {
		t.Error("stream-dev must never be packaged")
	}

	// The legacy `playright` identifier must not creep back into active manifests or configs.
	for _, path := range []string{
		"package.json",
		"src-tauri/tauri.conf.json",
		"src-tauri/tauri.windows.conf.json",
		"right-package.json",
		"journeys.toml",
		"switches.json",
		"legal-snapshot.config.json",
		".gate.toml",
	} {
		if strings.Contains(strings.ToLower(readText(t, path)), "playright") {
			t.Errorf("%s must use stream naming, not legacy playright", path)
		}
	}
}

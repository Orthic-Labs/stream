//! Compile- and CI-enforced regression guardrails covering Stream's past breakages:
//! version/manifest drift, Tauri capability & CSP leaks, platform config regressions
//! (NSIS uninstaller template, macOS overlay titlebar, LGPL libmpv frameworks/resources),
//! accidental GPL mpv re-introduction, multi-webview `get_webview_window` pitfalls,
//! zero `unsafe` boundary, and fullscreen/titlebar CSS invariants.

use std::fs;
use std::path::{Path, PathBuf};

use serde_json::Value;

type TestResult = Result<(), String>;

fn repo_root() -> Result<PathBuf, String> {
    let parent = Path::new(env!("CARGO_MANIFEST_DIR")).parent();
    assert!(parent.is_some(), "src-tauri has a parent repo root");
    parent
        .map(Path::to_path_buf)
        .ok_or_else(|| "src-tauri has no parent repo root".to_owned())
}

fn read_text(rel: &str) -> Result<String, String> {
    let path = repo_root()?.join(rel);
    let res = fs::read_to_string(&path);
    assert!(res.is_ok(), "failed to read {}", path.display());
    res.map_err(|e| format!("failed to read {}: {e}", path.display()))
}

fn read_json(rel: &str) -> Result<Value, String> {
    let text = read_text(rel)?;
    let parsed: Result<Value, _> = serde_json::from_str(&text);
    assert!(parsed.is_ok(), "invalid JSON in {rel}");
    parsed.map_err(|e| format!("invalid JSON in {rel}: {e}"))
}

fn cargo_package_version(rel: &str) -> Result<String, String> {
    let text = read_text(rel)?;
    let mut in_pkg = false;
    for line in text.lines() {
        let trimmed = line.trim();
        if trimmed.starts_with('[') {
            in_pkg = trimmed == "[package]";
            continue;
        }
        if in_pkg {
            if let Some(rest) = trimmed.strip_prefix("version") {
                if let Some(val) = rest.trim_start().strip_prefix('=') {
                    return Ok(val.trim().trim_matches('"').to_owned());
                }
            }
        }
    }
    Err(format!("no [package] version found in {rel}"))
}

// rk-test: contract
#[test]
fn all_manifests_and_blackbox_scenario_share_one_version() -> TestResult {
    let pkg = read_json("package.json")?;
    let pkg_version_opt = pkg["version"].as_str();
    assert!(pkg_version_opt.is_some(), "package.json missing version");
    let pkg_version = pkg_version_opt
        .ok_or("package.json missing version")?
        .to_owned();
    assert_eq!(
        read_json("src-tauri/tauri.conf.json")?["version"].as_str(),
        Some(pkg_version.as_str()),
        "tauri.conf.json version drifted from package.json"
    );
    for manifest in [
        "src-tauri/Cargo.toml",
        "crates/engine/Cargo.toml",
        "crates/protocol/Cargo.toml",
        "crates/stream-server/Cargo.toml",
        "qa-e2e/Cargo.toml",
    ] {
        assert_eq!(
            cargo_package_version(manifest)?,
            pkg_version,
            "{manifest} version drifted from package.json"
        );
    }
    let scenario = read_text("tests/scenarios/engine-blackbox.scenario.toml")?;
    assert!(
        scenario.contains(&pkg_version),
        "tests/scenarios/engine-blackbox.scenario.toml does not expect version {pkg_version}"
    );
    Ok(())
}

// rk-test: contract
#[test]
fn tauri_capabilities_grant_only_the_main_window() -> TestResult {
    let cap_dir = repo_root()?.join("src-tauri/capabilities");
    let rd = fs::read_dir(&cap_dir);
    assert!(rd.is_ok(), "read capabilities dir");
    let entries: Vec<_> = rd
        .map_err(|e| format!("read capabilities dir: {e}"))?
        .filter_map(Result::ok)
        .filter(|e| e.path().extension().and_then(|s| s.to_str()) == Some("json"))
        .collect();
    assert!(
        !entries.is_empty(),
        "at least one capability file must exist"
    );
    for entry in entries {
        let path = entry.path();
        let text_res = fs::read_to_string(&path);
        assert!(text_res.is_ok(), "read capability {}", path.display());
        let text = text_res.map_err(|e| format!("read {}: {e}", path.display()))?;
        let json_res: Result<Value, _> = serde_json::from_str(&text);
        assert!(json_res.is_ok(), "parse capability {}", path.display());
        let json = json_res.map_err(|e| format!("parse {}: {e}", path.display()))?;
        let windows_opt = json["windows"].as_array();
        assert!(
            windows_opt.is_some(),
            "capability must declare windows array"
        );
        let windows =
            windows_opt.ok_or_else(|| format!("{} missing windows array", path.display()))?;
        let names: Vec<&str> = windows.iter().filter_map(Value::as_str).collect();
        assert_eq!(
            names,
            vec!["main"],
            "{} must grant IPC only to [\"main\"], never wildcards or service views",
            path.display()
        );
    }
    Ok(())
}

// rk-test: contract
#[test]
fn tauri_csp_blocks_framing_and_unsafe_eval() -> TestResult {
    let conf = read_json("src-tauri/tauri.conf.json")?;
    let csp_opt = conf["app"]["security"]["csp"].as_str();
    assert!(csp_opt.is_some(), "tauri.conf.json missing csp");
    let csp = csp_opt.ok_or("tauri.conf.json missing csp")?;
    assert!(
        csp.contains("frame-ancestors 'none'"),
        "CSP must deny framing"
    );
    assert!(
        !csp.contains("unsafe-eval"),
        "CSP must never allow unsafe-eval"
    );
    assert_eq!(
        conf["bundle"]["macOS"]["minimumSystemVersion"].as_str(),
        Some("15.0"),
        "tauri.conf.json minimumSystemVersion must stay 15.0"
    );
    Ok(())
}

// rk-test: contract
#[test]
fn platform_tauri_configs_preserve_installer_overlay_and_lgpl_libmpv() -> TestResult {
    let win = read_json("src-tauri/tauri.windows.conf.json")?;
    let nsis = &win["bundle"]["windows"]["nsis"];
    assert!(
        nsis["template"]
            .as_str()
            .is_some_and(|s| s.ends_with("nsis-in-place-upgrade.nsi")),
        "Windows NSIS template must keep nsis-in-place-upgrade.nsi for signed uninstallers"
    );
    assert!(
        nsis["installerHooks"]
            .as_str()
            .is_some_and(|s| s.ends_with("nsis-kill-tree.nsh")),
        "Windows NSIS hooks must keep nsis-kill-tree.nsh"
    );
    assert_eq!(
        win["bundle"]["resources"]["binaries/libmpv/*.dll"].as_str(),
        Some("./"),
        "Windows bundle must stage LGPL libmpv DLLs beside stream.exe"
    );
    let win_bins_opt = win["bundle"]["externalBin"].as_array();
    assert!(win_bins_opt.is_some(), "Windows externalBin missing");
    let win_bins: Vec<&str> = win_bins_opt
        .ok_or("Windows externalBin missing")?
        .iter()
        .filter_map(Value::as_str)
        .collect();
    assert!(
        !win_bins.iter().any(|b| b.contains("mpv")),
        "GPL mpv must not appear in Windows externalBin"
    );

    let mac = read_json("src-tauri/tauri.macos.conf.json")?;
    let mac_win = &mac["app"]["windows"][0];
    assert_eq!(mac_win["titleBarStyle"].as_str(), Some("Overlay"));
    assert_eq!(mac_win["hiddenTitle"].as_bool(), Some(true));
    assert!(mac_win["trafficLightPosition"]["x"].is_number());
    assert_eq!(
        mac["bundle"]["macOS"]["minimumSystemVersion"].as_str(),
        Some("15.0")
    );
    let frameworks_opt = mac["bundle"]["macOS"]["frameworks"].as_array();
    assert!(frameworks_opt.is_some(), "macOS frameworks missing");
    let frameworks: Vec<&str> = frameworks_opt
        .ok_or("macOS frameworks missing")?
        .iter()
        .filter_map(Value::as_str)
        .collect();
    let stage_script = read_text("scripts/stage-libmpv.mjs")?;
    for dylib in [
        "libmpv.2.dylib",
        "libavcodec.63.dylib",
        "libavdevice.63.dylib",
        "libavfilter.12.dylib",
        "libavformat.63.dylib",
        "libavutil.61.dylib",
        "libswresample.7.dylib",
        "libswscale.10.dylib",
    ] {
        let expected = format!("binaries/libmpv/{dylib}");
        assert!(
            frameworks.contains(&expected.as_str()),
            "tauri.macos.conf.json missing framework {expected}"
        );
        assert!(
            stage_script.contains(dylib),
            "scripts/stage-libmpv.mjs missing {dylib}"
        );
    }
    Ok(())
}

// rk-test: contract
#[test]
fn no_gpl_mpv_artifacts_or_config_remain() -> TestResult {
    let root = repo_root()?;
    assert!(
        !root.join("assets/mpv/LICENSE.GPL").exists(),
        "assets/mpv/LICENSE.GPL must stay removed"
    );
    assert!(
        root.join("assets/mpv/LICENSE.LGPL").is_file(),
        "assets/mpv/LICENSE.LGPL must exist"
    );
    assert!(
        !root.join("scripts/stage-mpv.mjs").exists(),
        "legacy GPL scripts/stage-mpv.mjs must stay removed"
    );
    assert!(
        !root.join("src-tauri/mpv.entitlements.plist").exists(),
        "legacy GPL mpv.entitlements.plist must stay removed"
    );

    let release_cfg = read_text("right-release.config.json")?;
    for forbidden in [
        "mpv.exe",
        "mpv.app",
        "LICENSE.GPL",
        "mpv.entitlements.plist",
    ] {
        assert!(
            !release_cfg.contains(forbidden),
            "right-release.config.json must not reference legacy GPL artifact {forbidden}"
        );
    }
    Ok(())
}

// rk-test: contract
#[test]
fn gate_toml_and_release_build_inputs_cover_frontend_and_platform_configs() -> TestResult {
    let gate = read_text(".gate.toml")?;
    for required in [
        "index.html",
        "legal",
        "package.json",
        "pnpm-lock.yaml",
        "src",
        "tsconfig.json",
        "vite.config.ts",
        "scripts/stage-libmpv.mjs",
    ] {
        assert!(
            gate.contains(required),
            ".gate.toml must track {required} so edits invalidate cached builds"
        );
    }

    let release = read_json("right-release.config.json")?;
    let includes_opt = release["buildInputs"]["include"].as_array();
    assert!(includes_opt.is_some(), "buildInputs.include missing");
    let includes: Vec<&str> = includes_opt
        .ok_or("buildInputs.include missing")?
        .iter()
        .filter_map(Value::as_str)
        .collect();
    for required in [
        "src-tauri/tauri.conf.json",
        "src-tauri/tauri.*.conf.json",
        "assets/**",
        "scripts/**",
        "legal/**",
    ] {
        assert!(
            includes.contains(&required),
            "right-release.config.json buildInputs.include missing {required}"
        );
    }
    Ok(())
}

// rk-test: contract
#[test]
fn stream_has_zero_unsafe_and_zero_stray_get_webview_window() -> TestResult {
    let lint = read_json("rightkit-lint.json")?;
    assert_eq!(
        lint["ffi"].as_array().map(Vec::len),
        Some(0),
        "stream must keep zero FFI crates in rightkit-lint.json"
    );

    let root = repo_root()?;
    let mut rs_files = Vec::new();
    for dir in [
        "src-tauri/src",
        "crates/engine/src",
        "crates/protocol/src",
        "crates/stream-server/src",
    ] {
        let full = root.join(dir);
        let rd = fs::read_dir(&full);
        assert!(rd.is_ok(), "read {}", full.display());
        for entry in rd
            .map_err(|e| format!("read {}: {e}", full.display()))?
            .flatten()
        {
            let p = entry.path();
            if p.extension().and_then(|s| s.to_str()) == Some("rs") {
                rs_files.push(p);
            }
        }
    }
    assert!(!rs_files.is_empty());
    for file in rs_files {
        let text_res = fs::read_to_string(&file);
        assert!(text_res.is_ok(), "read {}", file.display());
        let text = text_res.map_err(|e| format!("read {}: {e}", file.display()))?;
        let name = file.file_name().and_then(|s| s.to_str()).unwrap_or("");
        assert!(
            !text.contains("unsafe {"),
            "{} must not contain unsafe blocks (FFI belongs in RightKit)",
            file.display()
        );
        if name != "window.rs" {
            assert!(
                !text.contains("get_webview_window("),
                "{} must use get_window(MAIN) instead of get_webview_window(MAIN) when service child views exist",
                file.display()
            );
        }
    }
    Ok(())
}

// rk-test: contract
#[test]
fn fullscreen_and_titlebar_css_invariants_hold() -> TestResult {
    let css = read_text("src/styles.css")?;
    assert!(
        css.contains(".pr-full .rk-top { display: none; }"),
        "src/styles.css must hide .rk-top in .pr-full fullscreen mode"
    );
    assert!(
        css.contains(".pr-providers { min-width: 0; flex-shrink: 1; }"),
        "src/styles.css must keep .pr-providers shrinkable so window controls stay visible"
    );
    Ok(())
}

// rk-test: contract
#[test]
fn shipped_app_has_zero_qa_deps_and_dev_entry_is_never_shipped() -> TestResult {
    let app_cargo = read_text("src-tauri/Cargo.toml")?;
    for forbidden in ["rightkit-qa-host", "rightkit-qa", "rightkit-control"] {
        assert!(
            !app_cargo.contains(forbidden),
            "shipped src-tauri/Cargo.toml must not depend on {forbidden}"
        );
    }

    let dev_cargo = read_text("crates/stream-dev/Cargo.toml")?;
    assert!(
        dev_cargo.contains("publish = false"),
        "stream-dev must stay unpublished"
    );
    assert!(
        dev_cargo.contains("rightkit-qa-host"),
        "stream-dev must depend on rightkit-qa-host"
    );
    assert!(
        dev_cargo.contains("rightkit-control"),
        "stream-dev must own the rightkit-control door"
    );
    let dev_manifest = read_text("crates/stream-dev/windows/app.manifest")?;
    assert!(
        dev_manifest.contains("<longPathAware"),
        "stream-dev Windows manifest must declare longPathAware for WebView2 CacheStorage paths"
    );

    let release = read_json("right-release.config.json")?;
    for (platform, pkg_key) in [("mac", "macPackage"), ("win", "winPackage")] {
        let dev_entry = &release["targets"][platform][pkg_key]["devEntry"];
        assert_eq!(
            dev_entry["package"].as_str(),
            Some("stream-dev"),
            "{platform} {pkg_key}.devEntry.package must be stream-dev"
        );
        assert_eq!(
            dev_entry["bin"].as_str(),
            Some("stream-dev"),
            "{platform} {pkg_key}.devEntry.bin must be stream-dev"
        );
        for shipped_key in [
            "sign",
            "notarize",
            "artifacts",
            "hardening",
            "installer",
            "updater",
        ] {
            let serialized = release["targets"][platform][shipped_key].to_string();
            assert!(
                !serialized.contains("stream-dev"),
                "stream-dev must never appear in targets.{platform}.{shipped_key}"
            );
        }
    }
    assert!(
        release["qa"].is_null(),
        "right-release.config.json must not retain the obsolete owner-pass qa block"
    );

    let qa_toml = read_text("rightkit-qa.toml")?;
    assert!(
        !qa_toml.contains("[ui]"),
        "rightkit-qa.toml must not retain the obsolete [ui] owner-pass section"
    );

    // Guardrail: legacy `playright` identifier must not creep back into active manifests or configs.
    for path in [
        "package.json",
        "src-tauri/tauri.conf.json",
        "src-tauri/tauri.windows.conf.json",
        "right-release.config.json",
        "rightkit-qa.toml",
        "switches.json",
        "legal-snapshot.config.json",
        ".gate.toml",
    ] {
        let text = read_text(path)?;
        assert!(
            !text.to_ascii_lowercase().contains("playright"),
            "{path} must use stream naming, not legacy playright"
        );
    }
    Ok(())
}

#!/usr/bin/env node
// Deterministic regression verifiers for Stream's historical bug register (`regressions.json`).
// Each case inspects the actual checked-out revision (no mocks) and fails with a unique,
// cause-specific message only when that historical defect is present.
import { existsSync, readFileSync } from "node:fs";
import { resolve } from "node:path";

const id = process.argv[2];
const read = (rel) => {
  const full = resolve(process.cwd(), rel);
  return existsSync(full) ? readFileSync(full, "utf8") : null;
};

const fail = (msg) => {
  console.error(`FAIL ${id}: ${msg}`);
  process.exit(1);
};
const pass = () => {
  console.log(`PASS ${id}`);
  process.exit(0);
};

switch (id) {
  case "R1": {
    const src = read("src-tauri/src/services.rs");
    if (!src || !src.includes("migrate_document_namespace")) {
      fail("legacy playright settings/legal namespace migration missing before Document::open_path");
    }
    pass();
  }
  case "R2": {
    const script = read("scripts/stage-libmpv.mjs");
    const pins = read("assets/mpv/libmpv-pins.json");
    if (!script || !pins || !script.includes("libmpv-pins.json") || !script.includes("createHash")) {
      fail("stage-libmpv.mjs does not verify staged libraries against assets/mpv/libmpv-pins.json SHA-256");
    }
    pass();
  }
  case "R3": {
    const proto = read("crates/protocol/src/lib.rs");
    const services = read("src-tauri/src/services.rs");
    if (
      !proto ||
      !services ||
      !proto.includes("credentials_migration_pending") ||
      !services.includes("credentials_migration_pending")
    ) {
      fail("device_id minting not guarded by credentials_migration_pending marker");
    }
    pass();
  }
  case "R4": {
    const hub = read("src-tauri/src/services_hub.rs");
    if (!hub || hub.includes("hide_until_loaded: true") || !hub.includes("hide_until_loaded: false")) {
      fail("cold service view hides webview before navigation (hide_until_loaded: true)");
    }
    pass();
  }
  case "R5": {
    const view = read("src/views/ServiceView.tsx");
    if (!view || view.includes("props.info.notes")) {
      fail("user-facing ServiceView loading splash exposes internal props.info.notes");
    }
    pass();
  }
  case "R6": {
    const trailer = read("src/components/Trailer.tsx");
    const player = read("src-tauri/src/player.rs");
    const trailerFixed = trailer && trailer.includes("clearInterval");
    const playerFixed = player && player.includes("MAX_GRANTED_FILES");
    if (!trailerFixed || !playerFixed) {
      fail("Trailer timeout interval leak or unbounded player granted-files map present");
    }
    pass();
  }
  case "R7": {
    const svcJson = read("src-tauri/resources/services.json");
    if (!svcJson || svcJson.includes("keep-playing")) {
      fail("services.json allows keep-playing background audio violating single-playback rule");
    }
    pass();
  }
  case "R8": {
    const app = read("src/App.tsx");
    const css = read("src/styles.css");
    if (
      !app ||
      !css ||
      !app.includes("service-fullscreen") ||
      !app.includes('classList.add("pr-full")') ||
      !css.includes(".pr-full .rk-top { display: none; }")
    ) {
      fail("service-fullscreen handler missing .pr-full titlebar hide in App.tsx / styles.css");
    }
    pass();
  }
  case "R9": {
    const devSh = read("scripts/dev-app.sh");
    if (!devSh || /(^|[^$])target\/release\b/.test(devSh)) {
      fail("scripts/dev-app.sh hardcodes target/release instead of CARGO_TARGET_DIR");
    }
    pass();
  }
  case "R10": {
    const wf = read(".github/workflows/build-release.yml");
    if (!wf || wf.includes("git fetch origin main --depth=0")) {
      fail("build-release.yml contains invalid git fetch origin main --depth=0");
    }
    pass();
  }
  default:
    fail(`unknown regression case id: ${id}`);
}

import assert from "node:assert/strict";
import { createHash } from "node:crypto";
import { readFileSync } from "node:fs";
import { dirname, join, resolve } from "node:path";
import { test } from "node:test";
import { fileURLToPath } from "node:url";

const root = resolve(dirname(fileURLToPath(import.meta.url)), "..", "..");
const read = (rel: string) => readFileSync(join(root, rel), "utf8");
const sha256 = (rel: string) => createHash("sha256").update(readFileSync(join(root, rel))).digest("hex");

test("third-party notice digests match committed pnpm-lock.yaml and Cargo.lock", () => {
  const pnpmHash = sha256("pnpm-lock.yaml");
  const cargoHash = sha256("Cargo.lock");
  const npmAppendixHash = sha256("legal/THIRD_PARTY_NPM_LICENSES.html");
  const notices = read("legal/THIRD_PARTY_NOTICES.md");
  const npmHtml = read("legal/THIRD_PARTY_NPM_LICENSES.html");

  assert.ok(/pnpm-lock\.yaml deps-sha256=[a-f0-9]{64}/.test(npmHtml), "THIRD_PARTY_NPM_LICENSES.html missing deps-sha256 provenance");
  assert.ok(notices.includes(pnpmHash), "THIRD_PARTY_NOTICES.md is stale for pnpm-lock.yaml");
  assert.ok(notices.includes(cargoHash), "THIRD_PARTY_NOTICES.md is stale for Cargo.lock");
  assert.ok(notices.includes(npmAppendixHash), "THIRD_PARTY_NOTICES.md is stale for THIRD_PARTY_NPM_LICENSES.html");
});

test("Player view keeps rect reporting, fullscreen class toggle, and embedded mode", () => {
  const playerTsx = read("src/views/Player.tsx");
  assert.ok(playerTsx.includes("useRectReporter(ref, report, !view.separateWindow)"));
  assert.ok(playerTsx.includes('document.documentElement.classList.add("pr-full")'));
  assert.ok(playerTsx.includes('document.documentElement.classList.remove("pr-full")'));
});

test("libmpv SHA-256 pin file covers every staged library for macOS and Windows", () => {
  const pins = JSON.parse(read("assets/mpv/libmpv-pins.json"));
  const stageScript = read("scripts/stage-libmpv.mjs");
  for (const [platform, listName] of [
    ["macos-arm64", "MAC_FILES"],
    ["windows-x64", "WIN_FILES"],
  ] as const) {
    const match = stageScript.match(new RegExp(`const ${listName} = \\[([\\s\\S]*?)\\];`));
    assert.ok(match, `missing ${listName} in scripts/stage-libmpv.mjs`);
    const names = Array.from(match[1].matchAll(/"([^"]+)"/g), (m) => m[1]);
    assert.ok(names.length >= 8, `unexpectedly few entries in ${listName}`);
    const map = pins[platform];
    assert.ok(map && typeof map === "object", `missing ${platform} pins`);
    for (const name of names) {
      assert.match(map[name] ?? "", /^[a-f0-9]{64}$/, `missing or invalid sha256 pin for ${platform}/${name}`);
    }
  }
});

test("GitHub Releases packaging, listings, updater endpoint, and clean build workflow match common shape", () => {
  const pkg = JSON.parse(read("right-package.json"));
  assert.equal(pkg.provider, "github-releases");
  assert.equal(pkg.repository, "Orthic-Labs/stream");
  assert.equal(pkg.mac.installer, "Stream_aarch64.dmg");
  assert.equal(pkg.windows.installer, "Stream_x64-setup.exe");

  const listings = JSON.parse(read("right-listings.json"));
  assert.equal(listings.repository, "Orthic-Labs/stream");
  assert.equal(listings.cask.token, "stream");
  assert.equal(listings.cask.file, pkg.mac.installer);
  assert.match(listings.cask.macos, /^[a-z]+(_[a-z]+)*$/);
  assert.equal(listings.winget.id, "OrthicLabs.Stream");
  assert.equal(listings.winget.file, pkg.windows.installer);

  const tauri = JSON.parse(read("src-tauri/tauri.conf.json"));
  assert.deepEqual(tauri.plugins.updater.endpoints, [
    "https://github.com/Orthic-Labs/stream/releases/latest/download/latest.json",
  ]);
  assert.ok(typeof tauri.plugins.updater.pubkey === "string" && tauri.plugins.updater.pubkey.length > 20);

  const wf = read(".github/workflows/build-release.yml");
  assert.ok(!wf.includes("sccache"), "build-release.yml must obey W1 (no sccache)");
  assert.ok(wf.includes("cygpath -u"), "build-release.yml must use cygpath -u for Windows tar");
  assert.ok(wf.includes("RIGHTKIT-QA-CONTROL-SERVER-PRESENT"), "build-release.yml must scan for QA markers");
  assert.ok(wf.includes("stage-libmpv.mjs"), "build-release.yml must verify and stage LGPL libmpv");
});

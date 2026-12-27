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

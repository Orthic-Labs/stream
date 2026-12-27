#!/usr/bin/env node
// Stages the LGPL libmpv and shared FFmpeg 9.1 libraries built with rightkit-ffmpeg 0.3.8 recipes
// (`recipes/build-libmpv-macos.sh` on Apple Silicon macOS, `recipes/build-libmpv-windows.sh` on Windows x64)
// into `src-tauri/binaries/libmpv/` for bundling inside the app (Contents/Frameworks on macOS, install root on Windows).
import { execFileSync } from "node:child_process";
import { createHash } from "node:crypto";
import { chmodSync, copyFileSync, existsSync, mkdirSync, readFileSync, rmSync } from "node:fs";
import { homedir } from "node:os";
import { dirname, join, resolve } from "node:path";
import { fileURLToPath } from "node:url";

const root = resolve(dirname(fileURLToPath(import.meta.url)), "..");
const dest = join(root, "src-tauri", "binaries", "libmpv");
const pinsPath = join(root, "assets", "mpv", "libmpv-pins.json");

const MAC_FILES = [
  "libmpv.2.dylib",
  "libavcodec.63.dylib",
  "libavdevice.63.dylib",
  "libavfilter.12.dylib",
  "libavformat.63.dylib",
  "libavutil.61.dylib",
  "libswresample.7.dylib",
  "libswscale.10.dylib",
];

const WIN_FILES = [
  "libmpv-2.dll",
  "avcodec-63.dll",
  "avdevice-63.dll",
  "avfilter-12.dll",
  "avformat-63.dll",
  "avutil-61.dll",
  "swresample-7.dll",
  "swscale-10.dll",
  "libwinpthread-1.dll",
  "libstdc++-6.dll",
  "libgcc_s_seh-1.dll",
];

const isMac = process.platform === "darwin";
const isWin = process.platform === "win32";
if (!isMac && !isWin) {
  console.log(`stage-libmpv: nothing to stage on ${process.platform}`);
  process.exit(0);
}

const files = isMac ? MAC_FILES : WIN_FILES;
const sub = isMac ? "macos-arm64" : "windows-x64";
const sourceDir = join(homedir(), ".cache", "rightkit-libmpv", sub);

if (!existsSync(sourceDir)) {
  throw new Error(
    `stage-libmpv: missing LGPL libmpv directory ${sourceDir}. ` +
      `Build it with rightkit-ffmpeg 0.3.8 recipes/build-libmpv-${isMac ? "macos" : "windows"}.sh ` +
      `and place the libraries in ${sourceDir}.`,
  );
}

const missing = files.filter((f) => !existsSync(join(sourceDir, f)));
if (missing.length) {
  throw new Error(`stage-libmpv: missing expected libraries in ${sourceDir}: ${missing.join(", ")}`);
}

if (!existsSync(pinsPath)) {
  throw new Error(`stage-libmpv: missing SHA-256 pin file ${pinsPath}`);
}
const pinsDoc = JSON.parse(readFileSync(pinsPath, "utf8"));
const platformPins = pinsDoc[sub];
if (!platformPins || typeof platformPins !== "object") {
  throw new Error(`stage-libmpv: missing "${sub}" pins in ${pinsPath}`);
}
for (const name of files) {
  const expected = platformPins[name];
  if (typeof expected !== "string" || !/^[a-f0-9]{64}$/.test(expected)) {
    throw new Error(`stage-libmpv: missing or invalid SHA-256 pin for ${sub}/${name} in ${pinsPath}`);
  }
  const actual = createHash("sha256").update(readFileSync(join(sourceDir, name))).digest("hex");
  if (actual !== expected) {
    throw new Error(
      `stage-libmpv: SHA-256 mismatch for ${sub}/${name}: expected ${expected}, got ${actual}`,
    );
  }
}

rmSync(dest, { recursive: true, force: true });
mkdirSync(dest, { recursive: true });

for (const name of files) {
  const target = join(dest, name);
  copyFileSync(join(sourceDir, name), target);
  if (isMac) chmodSync(target, 0o755);
}

if (isMac) {
  const run = (cmd, args) => execFileSync(cmd, args, { encoding: "utf8" });
  for (const name of files) {
    const target = join(dest, name);
    try {
      run("install_name_tool", ["-add_rpath", "@loader_path", target]);
    } catch {
      // Already carries @loader_path.
    }
    try {
      run("install_name_tool", [
        "-delete_rpath",
        "/Applications/Xcode.app/Contents/Developer/Toolchains/XcodeDefault.xctoolchain/usr/lib/swift/macosx",
        target,
      ]);
    } catch {
      // Already stripped.
    }
  }
  run("install_name_tool", ["-id", "@rpath/libmpv.2.dylib", join(dest, "libmpv.2.dylib")]);

  // Verify only Apple system libraries and @rpath FFmpeg/libmpv libraries are referenced.
  const otool = run("otool", ["-L", ...files.map((f) => join(dest, f))]);
  for (const line of otool.split(/\r?\n/)) {
    if (!/^\s/.test(line)) continue;
    const dep = line.trim().split(/\s+/)[0];
    if (!dep.startsWith("@rpath/") && !dep.startsWith("/usr/lib/") && !dep.startsWith("/System/")) {
      throw new Error(`stage-libmpv: unexpected non-system dylib import: ${dep}`);
    }
  }
}

console.log(`stage-libmpv: staged ${files.length} LGPL libraries from ${sourceDir} into ${dest}`);

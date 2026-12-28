#!/usr/bin/env bash
# Dev build of the desktop app for the dev-build workflow (CI runners only): unsigned, no updater artifacts (a dev
# build never holds the suite updater key). Windows: the NSIS installer. macOS: Stream.app zipped. Staged in dist-dev/.
set -euo pipefail
cd "$(dirname "$0")/.."

host="$(rustc -vV | sed -n 's/^host: //p')"
test -n "$host"

pnpm run build
TARGET_DIR="${CARGO_TARGET_DIR:-${GATE_TARGET_DIR:-target}}"
# The engine, the stream server and LGPL libmpv, as .gate.toml's package step has them.
cargo build --release --locked -p stream-engine -p stream-server --target "$host"
mkdir -p src-tauri/binaries
case "$host" in *windows*) exe=.exe ;; *) exe= ;; esac
for bin in stream-engine stream-server; do cp "$TARGET_DIR/$host/release/$bin$exe" "src-tauri/binaries/$bin-$host$exe"; done
node scripts/stage-libmpv.mjs

overrides='{"build":{"beforeBuildCommand":""},"bundle":{"createUpdaterArtifacts":false,"windows":{"nsis":{"installerHooks":null}}}}'
rm -rf dist-dev && mkdir -p dist-dev
case "$host" in
  *apple-darwin)
    pnpm exec tauri build --ci --bundles app --config "$overrides"
    ditto -c -k --keepParent "$TARGET_DIR/release/bundle/macos/Stream.app" dist-dev/Stream-macos.zip
    ;;
  *windows*)
    pnpm exec tauri build --ci --bundles nsis --config "$overrides"
    cp "$TARGET_DIR/release/bundle/nsis/"*-setup.exe dist-dev/
    ;;
  *) echo "dev-app: no dev build for $host" >&2; exit 1 ;;
esac
git rev-parse HEAD > dist-dev/commit.txt

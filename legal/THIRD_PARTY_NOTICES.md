# Stream Third-Party Notices

Build provenance: Stream 0.1.13, effective 2026-10-24.
inputs: pnpm-lock.yaml sha256 18b257026a0f2a6987877ca791bbef8118182c48588863bd493b479102c6f3fc; Cargo.lock sha256 b8df9414e60f755fb117c53c9212ed863bb63363948b33cf5171b8a594f7690d; legal/THIRD_PARTY_NPM_LICENSES.html sha256 b9be5287f9e48f9b6b0141aadcd39ae1c8a80df7c8d2f36b22f6f1f8b31265fe.
generated-by=@rightkit/legal legal-snapshot from legal/NOTICES.template.md

Stream's own source code is licensed under the Apache License 2.0. Stream includes third-party software that stays under its own licences. This notice does not reduce any permission those licences grant.

## npm packages

The production npm packages bundled into the Stream interface, with their licence texts, are in the appendix THIRD_PARTY_NPM_LICENSES.html (sha256 above). RightKit packages (`@rightkit/*`) are not listed there; each declares its licence in its own package manifest.

## Fonts

The interface bundles Inter and Instrument Serif, each under the SIL Open Font License 1.1. Their copyright notices and the licence text are in THIRD_PARTY_NPM_LICENSES.html.

## Service names and icons

The names and icons of the streaming services and of Stremio belong to their owners. The app loads the icons from each service's own site; they are not part of this repository, and the Apache License does not cover them.

## Rust crates

The Rust crates linked into the Stream program are exactly those locked by Cargo.lock (sha256 above); each crate's licence is declared in its manifest on crates.io.

## libmpv and FFmpeg

Stream loads LGPL builds of `libmpv` (https://mpv.io) and shared FFmpeg 9.1 libraries (https://ffmpeg.org) dynamically at run time (`libmpv-2.dll` + `av*.dll`/`sw*.dll` on Windows x64; `libmpv.2.dylib` + `lib{av,sw}*.dylib` in `Contents/Frameworks` on Apple Silicon macOS). These libraries are built with `-Dgpl=false -Dcplayer=false` (mpv) and `--disable-gpl --disable-nonfree` (FFmpeg) under the GNU Lesser General Public License, version 2.1 or later (LGPL-2.1-or-later). The Apache License does not apply to them, and users may replace the shipped dynamic libraries with compatible LGPL builds.

Built using the pinned recipes in `rightkit-ffmpeg 0.3.8` (`recipes/build-libmpv-macos.sh` and `recipes/build-libmpv-windows.sh`):

- **mpv 0.42.0** (commit `b0841e8c4d156b8403dc1876c4cbd9011eb583f3`, LGPL-2.1-or-later with `-Dgpl=false -Dcplayer=false -Dlibmpv=true`): https://github.com/mpv-player/mpv/tree/b0841e8c4d156b8403dc1876c4cbd9011eb583f3
- **FFmpeg 9.1** (`ffmpeg-9.1.tar.xz`, SHA-256 `1a4d394ae63d190a526cd052eb4415c156b5c5e2df37efab41a7de0b8fde2433`, LGPL-2.1-or-later, `--disable-gpl --disable-nonfree --enable-shared`, SChannel/D3D11VA/DXVA2 on Windows and Secure Transport/VideoToolbox/AudioToolbox on macOS): https://ffmpeg.org/releases/ffmpeg-9.1.tar.xz
- **libplacebo 7.387.0** (commit `275f7dea27924cdd34ab2e6c20e448b6bc4fab65`, LGPL-2.1-or-later): https://github.com/haasn/libplacebo/tree/275f7dea27924cdd34ab2e6c20e448b6bc4fab65
- **libass 0.17.3** (ISC), **FreeType 2.13.3** (FTL), **FriBidi 1.0.16** (LGPL-2.1-or-later), **HarfBuzz 10.1.0** (MIT-Modern-Variant).
- **Windows x64 toolchain runtime libraries:** `libwinpthread-1.dll` (MIT / BSD-3-Clause), `libstdc++-6.dll` and `libgcc_s_seh-1.dll` (GPL-3.0-or-later WITH GCC-exception-3.1).

The full LGPLv2.1 licence text is included in `assets/mpv/LICENSE.LGPL`. Corresponding source code and build recipes are available from the upstream links above and from RightKit (`rightkit-ffmpeg 0.3.8`), and on request from the publisher for three years from distribution.

## librqbit (stream server sidecar)

`playright-stream-server` uses librqbit (Apache-2.0) and its dependencies under their respective licences.

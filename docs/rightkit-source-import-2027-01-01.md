# RightKit ownership source import — HOLD

This draft preserves the exact current source of 3 reviewed Stream crates (35 tracked files) from [`bogusyogi/rightkit@68454ca1e3ec`](https://github.com/bogusyogi/rightkit/tree/68454ca1e3ec2355a1d68340f8d9daab83cb8d5a). All source, tests, assets, manifests and existing license notices match the source Git blobs. No source history is transplanted.

## Imported packages

- `rightkit-media-library` version `0.1.1` from `crates/rightkit-media-library`.
- `rightkit-stream-server` version `0.1.2` from `crates/rightkit-stream-server`.
- `rightkit-stremio` version `0.1.1` from `crates/rightkit-stremio`.

## Integration hold

The source is intentionally not registered in product workspaces or wired into consumers. Do not merge, install, release, publish, run migration, execute the imported services, or remove existing RightKit packages from this draft. Stage 0 Gate/CI completion and exact product compatibility, independent review, and qualification are required before integration. Existing published packages and current runtime behavior must remain available until replacement parity and rollback are established.

External source-relative crate references remain unchanged in the snapshot. Resolve them through the approved owner boundary and exact published artifacts, retain feature/target constraints, and regenerate product lock files only during authorized integration. No conditional package was imported.

## Existing external path dependency source versions

These versions describe the frozen RightKit workspace, not verification that corresponding registry artifacts are published or compatible with the eventual product integration.

- `rightkit-child-process` — `0.5.26`
- `rightkit-credentials` — `0.5.20`
- `rightkit-crypto` — `0.1.4`
- `rightkit-db` — `0.5.16`
- `rightkit-fs` — `0.5.10`
- `rightkit-http` — `0.4.5`
- `rightkit-sidecar` — `0.3.6`

Qualification status: **not run**. Exact source preservation is not compile, native, runtime, or performance evidence. CI is intentionally not initiated while Stage 0 work is held; required checks are not waived.

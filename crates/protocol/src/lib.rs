//! Shell <-> engine wire contract. The envelope (`hello`, `request`, `event`, `response`, and errors
//! that carry `retryable`) and the built-in `ping`/`doctor`/`shutdown` methods are rightkit-job-queue's
//! serve contract. This crate names the app's own methods and job kinds on top of it, and the one
//! private data root that the shell and the engine both resolve (including one-time migration from
//! the legacy `playright` app folder, OS credentials, and macOS WebKit stores).
use std::fmt::Display;
use std::path::{Path, PathBuf};
use std::sync::OnceLock;

use rightkit_fs::error::FsError;
use rightkit_fs::{
    atomic_write_private, copy_tree, publish_dir_with, remove_tree, CopyOptions, DirPublishPolicy,
    RemoveOptions,
};
use rightkit_instance::single_instance::{
    ClaimOptions, ClaimOutcome, InstanceMessage, SingleInstance,
};
use rightkit_roots::mode::{self, AppId, AppRoots, Mode};
use rightkit_roots::{AppRoot, MigrateOptions};

pub use rightkit_job_queue::{JobError, JobResult};

/// Engine name in the `hello` frame and in `doctor`.
pub const ENGINE_NAME: &str = "stream-engine";
/// Synchronous domain command: served by the CLI and the sidecar alike.
pub const METHOD_ECHO: &str = "echo";
/// Job kind for domain work submitted through `job.submit`. `echo` is the template's only kind.
pub const JOB_KIND_ECHO: &str = "echo";

/// Engine commands (docs/IMPLEMENTATION-CONTRACT.md). Served to the window through `engine_call` and as the CLI.
pub mod methods {
    pub const ADDONS_LIST: &str = "addons.list";
    pub const ADDONS_INSTALL: &str = "addons.install";
    pub const ADDONS_REMOVE: &str = "addons.remove";
    pub const CATALOGS_HOME: &str = "catalogs.home";
    pub const CATALOGS_PAGE: &str = "catalogs.page";
    pub const CATALOGS_EPISODES: &str = "catalogs.episodes";
    pub const META_GET: &str = "meta.get";
    pub const META_NEXT: &str = "meta.next";
    pub const STREAMS_LIST: &str = "streams.list";
    pub const STREAMS_RESOLVE: &str = "streams.resolve";
    pub const STREAMS_PLAYED: &str = "streams.played";
    pub const SUBTITLES_LIST: &str = "subtitles.list";
    pub const ACCOUNT_STATUS: &str = "account.status";
    pub const ACCOUNT_LOGIN: &str = "account.login";
    pub const ACCOUNT_LOGOUT: &str = "account.logout";
    pub const LIBRARY_LIST: &str = "library.list";
    pub const PROGRESS_SAVE: &str = "progress.save";
    pub const PROGRESS_LIST: &str = "progress.list";
    pub const PROGRESS_RESUME: &str = "progress.resume";
    pub const WATCHED_SET: &str = "watched.set";
    pub const WATCHED_LIST: &str = "watched.list";
    pub const HISTORY_RECORD: &str = "history.record";
    pub const HISTORY_LIST: &str = "history.list";
    pub const WATCHLIST_ADD: &str = "watchlist.add";
    pub const WATCHLIST_REMOVE: &str = "watchlist.remove";
    pub const WATCHLIST_LIST: &str = "watchlist.list";
    pub const SEARCH_UNIFIED: &str = "search.unified";
    pub const TMDB_STATUS: &str = "tmdb.status";
    pub const TMDB_SET: &str = "tmdb.set";
}

// The `test-profile` feature is the private test entry's copy of the app (orthic OD-54): its own folder, keys, instance
// name and web storage, and nothing carried over from the owner's installs. The shipped binary refuses to build with it.

/// The app's name for its data folder and its single instance.
pub const PROFILE: &str = if cfg!(feature = "test-profile") {
    "stream-test"
} else {
    "stream"
};
/// The OS credential-store namespace: the bundle identifier (`tauri.conf.json` `identifier`). Frozen per app.
pub const CREDENTIAL_NAMESPACE: &str = if cfg!(feature = "test-profile") {
    "com.orthiclabs.stream.test"
} else {
    "com.orthiclabs.stream"
};
/// Legacy credential namespace from pre-rename builds, read once during migration.
pub const LEGACY_CREDENTIAL_NAMESPACE: &str = if cfg!(feature = "test-profile") {
    "com.orthiclabs.playright.test"
} else {
    "com.orthiclabs.playright"
};
/// All OS credential account keys migrated once from `com.orthiclabs.playright` to `com.orthiclabs.stream`.
pub const LEGACY_CREDENTIAL_ACCOUNTS: &[&str] = &["device-id", "tmdb-api-key", "stremio-account"];
/// Legacy folder name under `Orthic Labs` from pre-rename builds, migrated once via `rightkit-roots`.
pub const LEGACY_APP_DIR: &str = "playright";
/// This app's identity for `rightkit_roots::mode`: the binding key and the folder name under the suite.
pub const APP: AppId = AppId::new(PROFILE);

const MIGRATIONS_DIR: &str = "migrations";
const CREDENTIALS_DONE: &str = "credentials.done";
const CREDENTIALS_PENDING: &str = "credentials.pending";
const WEBKIT_DONE: &str = "webkit.done";
const WEBKIT_PENDING: &str = "webkit.pending";

/// The release-or-test decision, made once per process. Every binary of the app reaches it before it opens a
/// store, a log or a credential (`app_data_root` calls it). Every build decides "release": the real
/// per-user roots, with no override read from the environment.
pub fn init() -> &'static Mode {
    mode::init_or_exit(&APP)
}

fn migrations_dir(data_root: &Path) -> PathBuf {
    data_root.join(MIGRATIONS_DIR)
}

fn write_marker(path: &Path, label: &str) -> Result<(), String> {
    if let Some(parent) = path.parent() {
        rightkit_fs::ensure_private_dir(parent).map_err(|e| e.to_string())?;
    }
    atomic_write_private(path, format!("{label}\n").as_bytes())
        .map_err(|e| format!("write migration marker {}: {e}", path.display()))
}

fn remove_path_best_effort(path: &Path) {
    let opts = RemoveOptions::default().remove_read_only(true);
    if let Err(err) = remove_tree(path, &opts) {
        eprintln!("stream: clean {}: {err}", path.display());
    }
}

fn has_existing_profile_state(data_root: &Path) -> bool {
    data_root.join("settings.json").is_file()
        || data_root.join("library.db").is_file()
        || data_root.join("stremio").is_dir()
}

/// One-time verified copy from a legacy `playright` root into `roots.app_dir` using `rightkit-roots`.
/// Holds the legacy `playright` single-instance claim while copying so a live pre-rename process cannot
/// write to `library.db` (WAL) during migration; refuses cleanly if an old instance is running.
/// Leaves the legacy folder intact, never overwrites an existing `stream` store, and arms pending
/// one-time credential/WebKit migration markers on success.
pub fn migrate_legacy_root(roots: &AppRoots, legacy: &Path) -> Result<bool, String> {
    migrate_legacy_root_with_claim(
        roots,
        legacy,
        ClaimOptions::with_legacy(LEGACY_CREDENTIAL_NAMESPACE).holding_legacy(),
    )
}

fn migrate_legacy_root_with_claim(
    roots: &AppRoots,
    legacy: &Path,
    claim_options: ClaimOptions,
) -> Result<bool, String> {
    if !legacy.is_dir() || legacy == roots.app_dir {
        return Ok(false);
    }
    let app_root = AppRoot::for_app(roots).map_err(|e| e.to_string())?;
    match app_root
        .migration_state(legacy)
        .map_err(|e| e.to_string())?
    {
        Some(state) if state.is_usable() => return Ok(false),
        None if roots.app_dir.join("data").join("settings.json").is_file() => return Ok(false),
        _ => {}
    }
    let _legacy_guard = match SingleInstance::claim_in_with(
        &roots.suite,
        LEGACY_APP_DIR,
        claim_options,
        InstanceMessage::from_process(),
        |_| {},
    ) {
        ClaimOutcome::Primary(guard) => guard,
        ClaimOutcome::Forwarded => {
            return Err(
                "cannot migrate legacy playright data while PlayRight is running; close it first"
                    .to_owned(),
            );
        }
        ClaimOutcome::Failed(failure) => {
            return Err(format!(
                "cannot verify legacy playright is closed before migration: {failure}"
            ));
        }
    };
    // Service profiles under `data/profiles/` may contain WebView/WebKit symlinks, reparse points,
    // or ephemeral sockets. `rightkit-roots` preserves regular links and skips transient specials.
    let opts = MigrateOptions::strict()
        .preserve_links(true)
        .skip_ephemeral_specials(true)
        .skip_reparse_points(true)
        .optional_links(|_| true);
    app_root
        .migrate_from_with(legacy, opts)
        .map_err(|e| format!("migrate legacy playright data into stream: {e}"))?;
    let data_root = roots.app_dir.join("data");
    let dir = migrations_dir(&data_root);
    write_marker(&dir.join(CREDENTIALS_PENDING), "pending")?;
    write_marker(&dir.join(WEBKIT_PENDING), "pending")?;
    Ok(true)
}

fn ensure_migrated_once(roots: &AppRoots) -> Result<(), String> {
    static DONE: OnceLock<Result<(), String>> = OnceLock::new();
    // The old install's data is the owner's: a test profile starts without it.
    if cfg!(feature = "test-profile") {
        return Ok(());
    }
    DONE.get_or_init(|| {
        let legacy = roots.app_dir.with_file_name(LEGACY_APP_DIR);
        migrate_legacy_root(roots, &legacy).map(|_| ())
    })
    .clone()
}

/// This app's private folder under the suite root, migrating legacy `playright` data once if present.
pub fn app_folder() -> Result<PathBuf, String> {
    let roots = mode::roots(&APP, init()).map_err(|e| e.to_string())?;
    ensure_migrated_once(&roots)?;
    Ok(roots.app_dir)
}

/// This app's private data root: `<app folder>/data`, owner-only. Migrates legacy `playright` data once
/// before creating or opening any store under `<suite>/stream/data`.
pub fn app_data_root() -> Result<PathBuf, String> {
    let dir = app_folder()?.join("data");
    rightkit_fs::ensure_private_dir(&dir).map_err(|e| e.to_string())?;
    Ok(dir)
}

/// True while a legacy `playright` credential copy is still pending (for example after the OS
/// credential store was locked on an earlier launch). Callers must not mint a new `device-id`
/// while this is true, or a later retry would keep the new identity instead of the migrated one.
pub fn credentials_migration_pending(data_root: &Path) -> bool {
    let dir = migrations_dir(data_root);
    dir.join(CREDENTIALS_PENDING).is_file() && !dir.join(CREDENTIALS_DONE).is_file()
}

/// Durable one-time migration of OS credentials from `com.orthiclabs.playright` into
/// `com.orthiclabs.stream`.
/// - Once `migrations/credentials.done` exists, legacy credentials are NEVER read again (so a sign-out
///   or cleared TMDB key stays cleared across relaunches).
/// - On a fresh migration (`migrations/credentials.pending` present), missing slots are copied once;
///   any store read/write failure returns `Err` without writing `.done` so the next launch retries.
/// - For profiles already migrated by earlier pre-marker `0.1.14` builds (profile files exist without
///   `credentials.pending`), records `.done` immediately without reading legacy so an earlier sign-out
///   is never undone.
pub fn migrate_credentials_once<V, E: Display>(
    data_root: &Path,
    accounts: &[&str],
    mut get_current: impl FnMut(&str) -> Result<Option<V>, E>,
    mut get_legacy: impl FnMut(&str) -> Result<Option<V>, E>,
    mut set_current: impl FnMut(&str, &V) -> Result<(), E>,
) -> Result<bool, String> {
    let dir = migrations_dir(data_root);
    let done = dir.join(CREDENTIALS_DONE);
    if done.is_file() {
        return Ok(false);
    }
    let pending = dir.join(CREDENTIALS_PENDING);
    if !pending.is_file() {
        if has_existing_profile_state(data_root) {
            write_marker(&done, "done-pre-existing")?;
        }
        return Ok(false);
    }
    let mut migrated = false;
    for &account in accounts {
        let current =
            get_current(account).map_err(|e| format!("read current credential {account}: {e}"))?;
        if current.is_some() {
            continue;
        }
        if let Some(secret) =
            get_legacy(account).map_err(|e| format!("read legacy credential {account}: {e}"))?
        {
            set_current(account, &secret)
                .map_err(|e| format!("write migrated credential {account}: {e}"))?;
            migrated = true;
        }
    }
    write_marker(&done, "done")?;
    remove_path_best_effort(&pending);
    Ok(migrated)
}

fn dir_is_non_empty(path: &Path) -> Result<bool, String> {
    let mut entries =
        std::fs::read_dir(path).map_err(|e| format!("read {}: {e}", path.display()))?;
    Ok(entries
        .next()
        .transpose()
        .map_err(|e| e.to_string())?
        .is_some())
}

fn copy_dir_if_absent_or_empty(
    src: &Path,
    dest: &Path,
    staging_label: &str,
) -> Result<bool, String> {
    if !src.is_dir() {
        return Ok(false);
    }
    if dest.is_dir() && dir_is_non_empty(dest)? {
        return Ok(false);
    }
    let parent = dest
        .parent()
        .ok_or_else(|| format!("destination has no parent: {}", dest.display()))?;
    rightkit_fs::ensure_private_dir(parent).map_err(|e| e.to_string())?;
    let staging = parent.join(format!(".{staging_label}.rkmigrate-{}", std::process::id()));
    if staging.exists() {
        remove_path_best_effort(&staging);
    }
    if let Err(e) = copy_tree(src, &staging, CopyOptions::new(true, true)) {
        remove_path_best_effort(&staging);
        return Err(format!(
            "copy legacy WebKit store {} -> {}: {e}",
            src.display(),
            dest.display()
        ));
    }
    match publish_dir_with(&staging, dest, DirPublishPolicy::AbsentOrEmpty) {
        Ok(_) => Ok(true),
        Err(FsError::AlreadyExists(_)) => {
            remove_path_best_effort(&staging);
            Ok(false)
        }
        Err(e) => {
            remove_path_best_effort(&staging);
            Err(format!(
                "publish migrated WebKit store {}: {e}",
                dest.display()
            ))
        }
    }
}

/// Durable one-time non-destructive copy of macOS WKWebView stores (`WebsiteDataStore/<uuid>` and
/// `WebsiteData`) from `legacy_webkit` into `target_webkit`, guarded by `migrations/webkit.done`.
/// - Once `webkit.done` exists, legacy WebKit stores are NEVER read again (so a cleared/reset service
///   profile stays empty across relaunches).
/// - On a fresh migration (`migrations/webkit.pending` present), copies stores once; any copy/publish
///   failure returns `Err` without writing `.done` so the next launch retries.
/// - For profiles already migrated by earlier pre-marker `0.1.14` builds (no `webkit.pending`, and
///   existing `stream` profile or target WebKit store already present), records `.done` immediately
///   without reading legacy so a cleared store is never resurrected.
pub fn migrate_legacy_webkit_dir(
    data_root: &Path,
    legacy_webkit: &Path,
    target_webkit: &Path,
) -> Result<bool, String> {
    let dir = migrations_dir(data_root);
    let done = dir.join(WEBKIT_DONE);
    if done.is_file() {
        return Ok(false);
    }
    let pending = dir.join(WEBKIT_PENDING);
    if !pending.is_file() {
        let target_populated = target_webkit.join("WebsiteDataStore").is_dir()
            && dir_is_non_empty(&target_webkit.join("WebsiteDataStore"))?;
        if has_existing_profile_state(data_root) || target_populated {
            write_marker(&done, "done-pre-existing")?;
        }
        return Ok(false);
    }
    if !legacy_webkit.is_dir() || legacy_webkit == target_webkit {
        write_marker(&done, "done-no-legacy")?;
        remove_path_best_effort(&pending);
        return Ok(false);
    }
    let mut migrated = false;
    let legacy_stores = legacy_webkit.join("WebsiteDataStore");
    if legacy_stores.is_dir() {
        let target_stores = target_webkit.join("WebsiteDataStore");
        let entries = std::fs::read_dir(&legacy_stores)
            .map_err(|e| format!("read {}: {e}", legacy_stores.display()))?;
        for entry in entries {
            let entry = entry.map_err(|e| e.to_string())?;
            let src = entry.path();
            if !src.is_dir() {
                continue;
            }
            let name = entry.file_name();
            let label = format!("wkstore-{}", name.to_string_lossy());
            if copy_dir_if_absent_or_empty(&src, &target_stores.join(&name), &label)? {
                migrated = true;
            }
        }
    }
    if copy_dir_if_absent_or_empty(
        &legacy_webkit.join("WebsiteData"),
        &target_webkit.join("WebsiteData"),
        "wkdata",
    )? {
        migrated = true;
    }
    write_marker(&done, "done")?;
    remove_path_best_effort(&pending);
    Ok(migrated)
}

/// On macOS, migrates legacy `com.orthiclabs.playright` WKWebView sign-in stores into
/// `com.orthiclabs.stream` once before any WKWebView opens. Holds the legacy `playright`
/// single-instance claim when a pending copy runs so an old PlayRight process cannot write cookies
/// mid-copy. No-op on other platforms or in test mode.
pub fn migrate_legacy_webkit_stores(data_root: &Path) -> Result<bool, String> {
    #[cfg(target_os = "macos")]
    {
        if init().is_test() {
            return Ok(false);
        }
        let pending = migrations_dir(data_root).join(WEBKIT_PENDING);
        let _legacy_guard = if pending.is_file() {
            match SingleInstance::claim_with_options(
                LEGACY_APP_DIR,
                ClaimOptions::with_legacy(LEGACY_CREDENTIAL_NAMESPACE).holding_legacy(),
                InstanceMessage::from_process(),
                |_| {},
            ) {
                ClaimOutcome::Primary(guard) => Some(guard),
                ClaimOutcome::Forwarded => {
                    return Err(
                        "cannot migrate legacy WebKit sign-ins while PlayRight is running; close it first"
                            .to_owned(),
                    );
                }
                ClaimOutcome::Failed(failure) => {
                    return Err(format!(
                        "cannot verify legacy playright is closed before WebKit migration: {failure}"
                    ));
                }
            }
        } else {
            None
        };
        let home = rightkit_fs::app_dirs::account_home().map_err(|e| e.to_string())?;
        let webkit = home.join("Library").join("WebKit");
        migrate_legacy_webkit_dir(
            data_root,
            &webkit.join(LEGACY_CREDENTIAL_NAMESPACE),
            &webkit.join(CREDENTIAL_NAMESPACE),
        )
    }
    #[cfg(not(target_os = "macos"))]
    {
        let _ = data_root;
        Ok(false)
    }
}

#[cfg(test)]
mod tests {
    use super::*;
    use rightkit_roots::Suite;
    use std::cell::RefCell;
    use std::collections::BTreeMap;

    // rk-test: pure
    #[test]
    fn legacy_playright_data_migrates_once_without_overwriting_existing_stream_data(
    ) -> Result<(), String> {
        let tmp = tempfile::tempdir().map_err(|e| e.to_string())?;
        let orthic = tmp.path().join("Orthic Labs");
        let suite = Suite::at(orthic.join("shared")).map_err(|e| e.to_string())?;
        let legacy = orthic.join(LEGACY_APP_DIR);
        std::fs::create_dir_all(legacy.join("data/profiles/youtube")).map_err(|e| e.to_string())?;
        std::fs::write(legacy.join("data/settings.json"), r#"{"version":1}"#)
            .map_err(|e| e.to_string())?;
        std::fs::write(legacy.join("data/profiles/youtube/state"), "signed-in")
            .map_err(|e| e.to_string())?;

        let roots = AppRoots {
            suite,
            app_dir: orthic.join("stream"),
        };

        // First call copies and verifies all files while leaving legacy untouched and arming pending markers.
        assert!(migrate_legacy_root_with_claim(
            &roots,
            &legacy,
            ClaimOptions::default(),
        )?);
        assert_eq!(
            std::fs::read_to_string(roots.app_dir.join("data/settings.json"))
                .map_err(|e| e.to_string())?,
            r#"{"version":1}"#
        );
        assert_eq!(
            std::fs::read_to_string(roots.app_dir.join("data/profiles/youtube/state"))
                .map_err(|e| e.to_string())?,
            "signed-in"
        );
        assert!(legacy.join("data/settings.json").is_file());
        assert!(roots
            .app_dir
            .join("data/migrations")
            .join(CREDENTIALS_PENDING)
            .is_file());
        assert!(roots
            .app_dir
            .join("data/migrations")
            .join(WEBKIT_PENDING)
            .is_file());

        // Second call is an idempotent no-op.
        assert!(!migrate_legacy_root_with_claim(
            &roots,
            &legacy,
            ClaimOptions::default(),
        )?);
        Ok(())
    }

    // rk-test: pure
    #[test]
    fn migrate_legacy_root_refuses_while_legacy_playright_instance_is_running() -> Result<(), String>
    {
        let tmp = tempfile::tempdir().map_err(|e| e.to_string())?;
        let orthic = tmp.path().join("Orthic Labs");
        let suite = Suite::at(orthic.join("shared")).map_err(|e| e.to_string())?;
        let legacy = orthic.join(LEGACY_APP_DIR);
        std::fs::create_dir_all(legacy.join("data")).map_err(|e| e.to_string())?;
        std::fs::write(legacy.join("data/library.db"), "live-wal").map_err(|e| e.to_string())?;

        // Simulate a running pre-rename playright process holding the suite's `playright` claim.
        let running = SingleInstance::claim_in_with(
            &suite,
            LEGACY_APP_DIR,
            ClaimOptions::default(),
            InstanceMessage::from_process(),
            |_| {},
        );
        assert!(running.is_primary());

        let roots = AppRoots {
            suite: Suite::at(orthic.join("shared")).map_err(|e| e.to_string())?,
            app_dir: orthic.join("stream"),
        };
        let err = migrate_legacy_root_with_claim(&roots, &legacy, ClaimOptions::default());
        assert!(
            err.is_err(),
            "migration must refuse while legacy playright holds claim"
        );
        assert!(!roots.app_dir.join("data/library.db").exists());

        // Once the legacy instance exits, migration succeeds cleanly.
        drop(running);
        assert!(migrate_legacy_root_with_claim(
            &roots,
            &legacy,
            ClaimOptions::default(),
        )?);
        assert!(roots.app_dir.join("data/library.db").is_file());
        Ok(())
    }

    // rk-test: pure
    #[test]
    fn existing_stream_settings_are_never_overwritten_by_legacy_root() -> Result<(), String> {
        let tmp = tempfile::tempdir().map_err(|e| e.to_string())?;
        let orthic = tmp.path().join("Orthic Labs");
        let suite = Suite::at(orthic.join("shared")).map_err(|e| e.to_string())?;
        let legacy = orthic.join(LEGACY_APP_DIR);
        std::fs::create_dir_all(legacy.join("data")).map_err(|e| e.to_string())?;
        std::fs::write(legacy.join("data/settings.json"), "old").map_err(|e| e.to_string())?;

        let stream_dir = orthic.join("stream");
        std::fs::create_dir_all(stream_dir.join("data")).map_err(|e| e.to_string())?;
        std::fs::write(stream_dir.join("data/settings.json"), "new").map_err(|e| e.to_string())?;

        let roots = AppRoots {
            suite,
            app_dir: stream_dir.clone(),
        };
        assert!(!migrate_legacy_root_with_claim(
            &roots,
            &legacy,
            ClaimOptions::default(),
        )?);
        assert_eq!(
            std::fs::read_to_string(stream_dir.join("data/settings.json"))
                .map_err(|e| e.to_string())?,
            "new"
        );
        Ok(())
    }

    // rk-test: pure
    #[test]
    fn credentials_migrate_once_and_sign_out_survives_reopen() -> Result<(), String> {
        let tmp = tempfile::tempdir().map_err(|e| e.to_string())?;
        let data_root = tmp.path().join("data");
        write_marker(
            &migrations_dir(&data_root).join(CREDENTIALS_PENDING),
            "pending",
        )?;

        let mut legacy = BTreeMap::from([
            ("device-id".to_owned(), "dev-1".to_owned()),
            ("tmdb-api-key".to_owned(), "tmdb-secret".to_owned()),
            ("stremio-account".to_owned(), "auth-token".to_owned()),
        ]);
        let current: RefCell<BTreeMap<String, String>> = RefCell::new(BTreeMap::new());

        // Failure on write leaves marker unwritten so next launch retries.
        let failed = migrate_credentials_once(
            &data_root,
            LEGACY_CREDENTIAL_ACCOUNTS,
            |k| Ok::<_, &str>(current.borrow().get(k).cloned()),
            |k| Ok(legacy.get(k).cloned()),
            |_k, _v| Err("keychain locked"),
        );
        assert!(failed.is_err());
        assert!(!migrations_dir(&data_root).join(CREDENTIALS_DONE).exists());
        assert!(migrations_dir(&data_root)
            .join(CREDENTIALS_PENDING)
            .is_file());

        // Retry succeeds and records done.
        assert!(migrate_credentials_once(
            &data_root,
            LEGACY_CREDENTIAL_ACCOUNTS,
            |k| Ok::<_, &str>(current.borrow().get(k).cloned()),
            |k| Ok(legacy.get(k).cloned()),
            |k, v| {
                current.borrow_mut().insert(k.to_owned(), v.clone());
                Ok(())
            },
        )?);
        assert_eq!(
            current.borrow().get("stremio-account").map(String::as_str),
            Some("auth-token")
        );
        assert_eq!(
            current.borrow().get("tmdb-api-key").map(String::as_str),
            Some("tmdb-secret")
        );
        assert!(migrations_dir(&data_root).join(CREDENTIALS_DONE).is_file());

        // User signs out of Stremio and clears TMDB key (legacy store still holds old values!).
        current.borrow_mut().remove("stremio-account");
        current.borrow_mut().remove("tmdb-api-key");

        // Reopen: legacy must NEVER be read again; user stays signed out.
        let mut legacy_reads = 0usize;
        assert!(!migrate_credentials_once(
            &data_root,
            LEGACY_CREDENTIAL_ACCOUNTS,
            |k| Ok::<_, &str>(current.borrow().get(k).cloned()),
            |k| {
                legacy_reads += 1;
                Ok(legacy.get(k).cloned())
            },
            |k, v| {
                current.borrow_mut().insert(k.to_owned(), v.clone());
                Ok(())
            },
        )?);
        assert_eq!(legacy_reads, 0);
        assert!(!current.borrow().contains_key("stremio-account"));
        assert!(!current.borrow().contains_key("tmdb-api-key"));
        assert!(legacy.contains_key("stremio-account"));
        legacy.clear();
        Ok(())
    }

    // rk-test: pure
    #[test]
    fn credentials_pre_existing_0114_profile_records_done_without_undoing_signout(
    ) -> Result<(), String> {
        let tmp = tempfile::tempdir().map_err(|e| e.to_string())?;
        let data_root = tmp.path().join("data");
        std::fs::create_dir_all(&data_root).map_err(|e| e.to_string())?;
        std::fs::write(data_root.join("settings.json"), r#"{"version":1}"#)
            .map_err(|e| e.to_string())?;

        // No credentials.pending (already migrated by 0.1.14), user signed out on 0.1.14.
        let current: RefCell<BTreeMap<String, String>> = RefCell::new(BTreeMap::new());
        let mut legacy_reads = 0usize;
        assert!(!migrate_credentials_once(
            &data_root,
            LEGACY_CREDENTIAL_ACCOUNTS,
            |k| Ok::<_, &str>(current.borrow().get(k).cloned()),
            |_k| {
                legacy_reads += 1;
                Ok(Some("old-stremio-token".to_owned()))
            },
            |k, v| {
                current.borrow_mut().insert(k.to_owned(), v.clone());
                Ok(())
            },
        )?);
        assert_eq!(legacy_reads, 0);
        assert!(current.borrow().is_empty());
        assert!(migrations_dir(&data_root).join(CREDENTIALS_DONE).is_file());
        Ok(())
    }

    // rk-test: pure
    #[test]
    fn webkit_migrates_once_and_cleared_store_stays_empty_on_reopen() -> Result<(), String> {
        let tmp = tempfile::tempdir().map_err(|e| e.to_string())?;
        let data_root = tmp.path().join("data");
        write_marker(&migrations_dir(&data_root).join(WEBKIT_PENDING), "pending")?;
        let webkit = tmp.path().join("WebKit");
        let legacy = webkit.join(LEGACY_CREDENTIAL_NAMESPACE);
        let target = webkit.join(CREDENTIAL_NAMESPACE);

        let uuid = "bc15882f-c11f-0eab-1b92-9e107a9ebe34";
        std::fs::create_dir_all(legacy.join("WebsiteDataStore").join(uuid).join("Cookies"))
            .map_err(|e| e.to_string())?;
        std::fs::write(
            legacy
                .join("WebsiteDataStore")
                .join(uuid)
                .join("Cookies/Cookies.binarycookies"),
            "signed-in-cookie",
        )
        .map_err(|e| e.to_string())?;
        std::fs::create_dir_all(legacy.join("WebsiteData")).map_err(|e| e.to_string())?;
        std::fs::write(legacy.join("WebsiteData/state"), "default-store")
            .map_err(|e| e.to_string())?;
        std::fs::create_dir_all(&target).map_err(|e| e.to_string())?;

        // First launch migrates once and writes webkit.done.
        assert!(migrate_legacy_webkit_dir(&data_root, &legacy, &target)?);
        let target_cookie = target
            .join("WebsiteDataStore")
            .join(uuid)
            .join("Cookies/Cookies.binarycookies");
        assert_eq!(
            std::fs::read_to_string(&target_cookie).map_err(|e| e.to_string())?,
            "signed-in-cookie"
        );
        assert!(migrations_dir(&data_root).join(WEBKIT_DONE).is_file());
        assert!(legacy
            .join("WebsiteDataStore")
            .join(uuid)
            .join("Cookies/Cookies.binarycookies")
            .is_file());

        // User clears/resets the service profile, leaving the store absent or empty.
        let store_dir = target.join("WebsiteDataStore").join(uuid);
        remove_path_best_effort(&store_dir);
        std::fs::create_dir_all(&store_dir).map_err(|e| e.to_string())?;

        // Reopen: legacy cookies must NOT return.
        assert!(!migrate_legacy_webkit_dir(&data_root, &legacy, &target)?);
        assert!(!target_cookie.exists());
        assert!(!dir_is_non_empty(&store_dir)?);
        Ok(())
    }

    // rk-test: pure
    #[test]
    fn webkit_pre_existing_0114_profile_records_done_without_resurrecting_cleared_store(
    ) -> Result<(), String> {
        let tmp = tempfile::tempdir().map_err(|e| e.to_string())?;
        let data_root = tmp.path().join("data");
        std::fs::create_dir_all(&data_root).map_err(|e| e.to_string())?;
        std::fs::write(data_root.join("settings.json"), r#"{"version":1}"#)
            .map_err(|e| e.to_string())?;

        let webkit = tmp.path().join("WebKit");
        let legacy = webkit.join(LEGACY_CREDENTIAL_NAMESPACE);
        let target = webkit.join(CREDENTIAL_NAMESPACE);

        let uuid_kept = "2f117324-8c85-8040-6b5e-47151dc0bb7b";
        let uuid_cleared = "bc15882f-c11f-0eab-1b92-9e107a9ebe34";
        for uuid in [uuid_kept, uuid_cleared] {
            std::fs::create_dir_all(legacy.join("WebsiteDataStore").join(uuid).join("Cookies"))
                .map_err(|e| e.to_string())?;
            std::fs::write(
                legacy
                    .join("WebsiteDataStore")
                    .join(uuid)
                    .join("Cookies/Cookies.binarycookies"),
                "legacy-cookie",
            )
            .map_err(|e| e.to_string())?;
        }
        std::fs::create_dir_all(
            target
                .join("WebsiteDataStore")
                .join(uuid_kept)
                .join("Cookies"),
        )
        .map_err(|e| e.to_string())?;
        std::fs::write(
            target
                .join("WebsiteDataStore")
                .join(uuid_kept)
                .join("Cookies/Cookies.binarycookies"),
            "current-stream-cookie",
        )
        .map_err(|e| e.to_string())?;

        // No webkit.pending (already migrated by 0.1.14): record done, never resurrect uuid_cleared.
        assert!(!migrate_legacy_webkit_dir(&data_root, &legacy, &target)?);
        assert!(migrations_dir(&data_root).join(WEBKIT_DONE).is_file());
        assert!(!target.join("WebsiteDataStore").join(uuid_cleared).exists());
        Ok(())
    }

    // rk-test: pure
    #[test]
    fn credentials_pending_stays_true_on_store_error_and_clears_after_success() -> Result<(), String>
    {
        let tmp = tempfile::tempdir().map_err(|e| e.to_string())?;
        let data_root = tmp.path().join("data");
        std::fs::create_dir_all(&data_root).map_err(|e| e.to_string())?;
        assert!(!credentials_migration_pending(&data_root));

        write_marker(
            &migrations_dir(&data_root).join(CREDENTIALS_PENDING),
            "pending",
        )?;
        assert!(credentials_migration_pending(&data_root));

        // Locked keychain fails read: pending must stay armed so callers do not mint a new device-id.
        let failed = migrate_credentials_once(
            &data_root,
            &["device-id"],
            |_| Ok::<Option<String>, &str>(None),
            |_| Err::<Option<String>, &str>("keychain locked"),
            |_, _| Ok::<(), &str>(()),
        );
        assert!(failed.is_err());
        assert!(credentials_migration_pending(&data_root));

        // Once unlocked, migration succeeds and clears the pending guard.
        let mut written = Vec::new();
        let ok = migrate_credentials_once(
            &data_root,
            &["device-id"],
            |_| Ok::<Option<String>, &str>(None),
            |_| Ok::<Option<String>, &str>(Some("legacy-dev-123".to_owned())),
            |k, v| {
                written.push((k.to_owned(), v.clone()));
                Ok::<(), &str>(())
            },
        )?;
        assert!(ok);
        assert_eq!(
            written,
            vec![("device-id".to_owned(), "legacy-dev-123".to_owned())]
        );
        assert!(!credentials_migration_pending(&data_root));
        Ok(())
    }
}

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

/// The private test entry's way to run the one-time migrations on roots the caller names. Built only for the test
/// profile, which the shipped program refuses to be built with, so the app has no way to reach it.
#[cfg(feature = "test-profile")]
pub mod qa {
    use std::path::Path;

    use rightkit_roots::Suite;

    use super::*;

    /// Run one migration `step` with every path under `root`. `Ok(true)` when something was carried over.
    pub fn migrate(root: &Path, step: &str) -> Result<bool, String> {
        match step {
            "legacy" => legacy_root(root, false),
            "legacy-running" => legacy_root(root, true),
            "credentials" => credentials(root),
            "webkit" => migrate_legacy_webkit_dir(
                &root.join("data"),
                &root.join("webkit-legacy"),
                &root.join("webkit-current"),
            ),
            other => Err(format!("unknown migration step: {other}")),
        }
    }

    /// `running` holds the legacy app's single-instance claim in the same suite, as its live process would.
    fn legacy_root(root: &Path, running: bool) -> Result<bool, String> {
        let orthic = root.join("Orthic Labs");
        let suite = || Suite::at(orthic.join("shared")).map_err(|e| e.to_string());
        let _holder = if running {
            let claim = SingleInstance::claim_in_with(
                &suite()?,
                LEGACY_APP_DIR,
                ClaimOptions::default(),
                InstanceMessage::from_process(),
                |_| {},
            );
            if !claim.is_primary() {
                return Err("the tester could not hold the legacy claim".to_owned());
            }
            Some(claim)
        } else {
            None
        };
        let roots = AppRoots {
            suite: suite()?,
            app_dir: orthic.join("stream"),
        };
        migrate_legacy_root(&roots, &orthic.join(LEGACY_APP_DIR))
    }

    /// A key store of plain files, `keys/current/<account>` and `keys/legacy/<account>`, so no OS store is touched.
    /// `keys/legacy.locked` refuses every legacy read and `keys/current.readonly` every write.
    fn credentials(root: &Path) -> Result<bool, String> {
        let keys = root.join("keys");
        let current = keys.join("current");
        let legacy = keys.join("legacy");
        let legacy_locked = keys.join("legacy.locked");
        let read_only = keys.join("current.readonly");
        let read = |file: PathBuf| match std::fs::read_to_string(file) {
            Ok(value) => Ok(Some(value)),
            Err(e) if e.kind() == std::io::ErrorKind::NotFound => Ok(None),
            Err(e) => Err(e.to_string()),
        };
        migrate_credentials_once(
            &root.join("data"),
            LEGACY_CREDENTIAL_ACCOUNTS,
            |account| read(current.join(account)),
            |account| {
                if legacy_locked.is_file() {
                    return Err("key store locked".to_owned());
                }
                read(legacy.join(account))
            },
            |account, secret: &String| {
                if read_only.is_file() {
                    return Err("key store locked".to_owned());
                }
                std::fs::create_dir_all(&current).map_err(|e| e.to_string())?;
                std::fs::write(current.join(account), secret).map_err(|e| e.to_string())
            },
        )
    }
}

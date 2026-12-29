//! The foundation owners the window host registers once, under one caller policy
//! (`rightkit_tauri_shell::host`, features `host-services` and `license`):
//!
//! * M10 settings: one `rightkit_app_settings` document under the data root, behind the
//!   `rightkit_settings_*` commands that `@rightkit/settings-ui/shell-adapter` and `@rightkit/onboarding` call.
//! * M14 legal acceptance: the native legal receipt (`rightkit_legal_receipt_*`). The renderer declares what the
//!   gate showed; the service compares it with the manifest compiled in here (`legal/legal-manifest.json` and the
//!   generated `src/generated/legal-contract.json`), stamps the time itself and stores the receipt.
//! * M12/M13 licence: `rightkit_license::LicenseClient` behind the `rightkit_license_*` commands
//!   (`@rightkit/license`). Until the app registers its appKey, licence host and public key ([`LICENSE`]), the client
//!   is `LicenseSetup::Disabled`: `status` answers `mode: disabled`, nothing touches the network, and the app runs.
//! * M17 HTTP: [`AppHttp`], the one `rightkit_http` client for the app's own calls, pinned to the registered licence
//!   host (first-party: that host only, HTTPS only). There is none while licensing is disabled.
//!
//! Every service trusts the `main` window only. The renderer never names a path, a namespace or a key.

use std::path::{Path, PathBuf};
use std::sync::Arc;

use rightkit_app_settings::Document;
use rightkit_credentials::Store;
use rightkit_device::{credentials::CredentialStore, DeviceService};
use rightkit_license::{
    DeviceIdError, DeviceIdSource, LicenseClient, LicenseClientConfig, LicenseSetup,
};
use rightkit_tauri_shell::host::{
    DeclaredDocument, DocumentReceiptStore, HostServices, LegalManifest, LegalReceiptService,
    ServiceTrust, SettingsBridge, SettingsHostService, StaticSchema,
};
use serde_json::Value;

/// The only window the template has (`tauri.conf.json`); every host service trusts it and nothing else.
pub const TRUSTED_WINDOWS: [&str; 1] = ["main"];

/// The settings document's namespace and schema version. Bump the version with a migration in the renderer.
pub const SETTINGS_NAMESPACE: &str = "stream";
pub const SETTINGS_VERSION: u32 = 1;
/// Top-level settings keys the renderer may write. `onboarding.state` is `@rightkit/onboarding`'s progress and its
/// mirror of the legal acceptance. Add each key the app's own settings write.
/// `providers.hidden` lists the services left out of the title bar and `providers.order` the order of the rest;
/// `playback.quality` is the quality chosen last, `trailers.off` and `spoilers.show` are switches.
pub const SETTINGS_KEYS: [&str; 10] = [
    "onboarding.state",
    "providers.hidden",
    "providers.order",
    "playback.quality",
    "trailers.off",
    "spoilers.show",
    "subtitles.lang",
    "subtitles.size",
    "subtitles.style",
    "subtitles.pos",
];

/// The legal receipt lives in its own document, beside the settings, so a settings reset never clears it.
const LEGAL_NAMESPACE: &str = "stream-legal";
const LEGACY_SETTINGS_NAMESPACE: &str = "playright";
const LEGACY_LEGAL_NAMESPACE: &str = "playright-legal";

/// What the app needs to license: the appKey the licence service knows, its brand host and the Ed25519 key that
/// verifies its tokens. Registered per app (bogusyogi/rightkit#272); never generated.
pub struct LicenseRegistration {
    pub app: &'static str,
    pub host: &'static str,
    pub public_key: [u8; 32],
}

/// `None` until the app is registered: licensing is then disabled (no network, `mode: disabled`) and the app runs.
pub const LICENSE: Option<LicenseRegistration> = None;

/// The generated legal inputs, compiled in: the manifest `legal-snapshot` writes and the acceptance contract the
/// release legal contract checks. The renderer imports the same two files.
const LEGAL_MANIFEST_JSON: &str = include_str!("../../legal/legal-manifest.json");
const LEGAL_CONTRACT_JSON: &str = include_str!("../../src/generated/legal-contract.json");

/// The manifest the receipt service compares a declaration with: the contract's acceptance version and material
/// digest, and every document as `@rightkit/legal`'s `acceptanceDeclaration` lists it (id, role, version, sha256,
/// treatment, material; no title or URL).
pub fn legal_manifest() -> Result<LegalManifest, String> {
    let manifest: Value = serde_json::from_str(LEGAL_MANIFEST_JSON).map_err(|e| e.to_string())?;
    let contract: Value = serde_json::from_str(LEGAL_CONTRACT_JSON).map_err(|e| e.to_string())?;
    let text = |v: &Value, key: &str| v.get(key).and_then(Value::as_str).map(str::to_owned);
    let version =
        text(&contract, "acceptanceVersion").ok_or("legal contract has no acceptanceVersion")?;
    if text(&manifest, "acceptanceVersion").as_deref() != Some(version.as_str()) {
        return Err(
            "legal manifest and contract disagree on the acceptance version; run legal-snapshot"
                .into(),
        );
    }
    let digest = text(&contract, "materialSha256").ok_or("legal contract has no materialSha256")?;
    let documents = manifest
        .get("documents")
        .and_then(Value::as_array)
        .ok_or("legal manifest has no documents")?
        .iter()
        .map(|d| DeclaredDocument {
            id: text(d, "id"),
            role: text(d, "role"),
            version: text(d, "version"),
            sha256: text(d, "sha256"),
            treatment: text(d, "treatment"),
            material: d.get("material").and_then(Value::as_bool),
            ..DeclaredDocument::default()
        })
        .collect();
    LegalManifest::new(version, digest, documents).map_err(|e| e.to_string())
}

/// Atomically rewrites a known pre-rename document namespace (`old_ns` -> `new_ns`) on `path` and
/// its `.bak` copy before `Document::open_path`, preserving `schemaVersion`, `values`, and
/// `revision`. Any other namespace is left untouched so `Document` still refuses foreign files.
fn migrate_document_namespace(path: &Path, old_ns: &str, new_ns: &str) -> Result<bool, String> {
    let bak = PathBuf::from(format!("{}.bak", path.display()));
    let mut changed = false;
    for candidate in [path.to_path_buf(), bak] {
        if !candidate.is_file() {
            continue;
        }
        let raw = std::fs::read_to_string(&candidate)
            .map_err(|e| format!("read {}: {e}", candidate.display()))?;
        let Ok(mut doc) = serde_json::from_str::<Value>(&raw) else {
            continue;
        };
        let Some(obj) = doc.as_object_mut() else {
            continue;
        };
        if obj.get("namespace").and_then(Value::as_str) != Some(old_ns) {
            continue;
        }
        obj.insert("namespace".into(), Value::String(new_ns.into()));
        let bytes = serde_json::to_vec_pretty(&doc).map_err(|e| e.to_string())?;
        rightkit_fs::atomic_write_private(&candidate, &bytes)
            .map_err(|e| format!("rewrite namespace in {}: {e}", candidate.display()))?;
        changed = true;
    }
    Ok(changed)
}

fn open_settings_document(data_root: &Path) -> Result<Document, String> {
    let path = data_root.join("settings.json");
    migrate_document_namespace(&path, LEGACY_SETTINGS_NAMESPACE, SETTINGS_NAMESPACE)?;
    Document::open_path(path, SETTINGS_NAMESPACE).map_err(|e| e.to_string())
}

fn open_legal_document(data_root: &Path) -> Result<Document, String> {
    let path = data_root.join("legal-receipt.json");
    migrate_document_namespace(&path, LEGACY_LEGAL_NAMESPACE, LEGAL_NAMESPACE)?;
    Document::open_path(path, LEGAL_NAMESPACE).map_err(|e| e.to_string())
}

/// The settings bridge over `<data root>/settings.json`.
pub fn settings_service(data_root: &Path) -> Result<SettingsHostService, String> {
    let document = open_settings_document(data_root)?;
    let schema = StaticSchema::new(SETTINGS_VERSION).keys(SETTINGS_KEYS);
    Ok(SettingsHostService::new(SettingsBridge::new(
        document, schema,
    )))
}

/// The legal receipt over `<data root>/legal-receipt.json`.
pub fn legal_service(data_root: &Path) -> Result<LegalReceiptService, String> {
    let document = open_legal_document(data_root)?;
    Ok(LegalReceiptService::new(
        legal_manifest()?,
        DocumentReceiptStore::new(document),
    ))
}

/// The device identity, as the licence client binds activations to it.
pub struct DeviceIds {
    pub device: Arc<DeviceService<CredentialStore>>,
    pub data_root: PathBuf,
}

impl DeviceIdSource for DeviceIds {
    fn device_id(&self) -> Result<String, DeviceIdError> {
        if stream_protocol::credentials_migration_pending(&self.data_root) {
            return Err(DeviceIdError);
        }
        self.device.get_or_create().map_err(|_| DeviceIdError)
    }

    fn device_id_hash(&self) -> Result<String, DeviceIdError> {
        self.device_id()
            .map(|id| rightkit_device::device_id_hash(&id))
    }
}

/// Disabled without a registration; otherwise a client over the app's credential store and its private
/// `<data root>/license` directory (operation lock, clock ledger, rotation locks).
pub fn license_setup(
    registration: Option<&LicenseRegistration>,
    store: Store,
    data_root: &Path,
) -> Result<LicenseSetup, String> {
    let Some(reg) = registration else {
        return Ok(LicenseSetup::Disabled);
    };
    let dir = data_root.join("license");
    rightkit_fs::ensure_private_dir(&dir).map_err(|e| e.to_string())?;
    let config = LicenseClientConfig::new(
        reg.app,
        reg.host,
        env!("CARGO_PKG_VERSION"),
        reg.public_key,
        store,
        dir,
    )
    .map_err(|e| e.to_string())?;
    Ok(LicenseSetup::configured(config))
}

pub fn license_client(
    setup: LicenseSetup,
    device: Arc<DeviceService<CredentialStore>>,
    data_root: PathBuf,
) -> Result<LicenseClient, String> {
    LicenseClient::new(setup, Arc::new(DeviceIds { device, data_root })).map_err(|e| e.to_string())
}

/// The app's HTTP client (M17): first-party to the licence host, HTTPS only, with the shared timeouts, bounded
/// bodies and retry policy of `rightkit_http`. Add a host here only for a service the app really calls.
pub struct AppHttp(pub rightkit_http::Client);

pub fn app_http(registration: Option<&LicenseRegistration>) -> Option<AppHttp> {
    let reg = registration?;
    let mut config = rightkit_http::ClientConfig::first_party(vec![reg.host.to_owned()]);
    config.user_agent = format!("Stream/{}", env!("CARGO_PKG_VERSION"));
    Some(AppHttp(rightkit_http::Client::new(config)))
}

/// Every host service, under one caller policy that trusts [`TRUSTED_WINDOWS`]. Logs are listed too: once host
/// services are installed, the renderer log commands ask this policy.
pub fn host_services(data_root: &Path, license: LicenseClient) -> Result<HostServices, String> {
    let trust = || ServiceTrust::for_labels(TRUSTED_WINDOWS);
    HostServices::builder()
        .settings(settings_service(data_root)?, trust())
        .legal(trust(), legal_service(data_root)?)
        .license_client(trust(), license)
        .logs(trust())
        .build()
        .map_err(|e| e.to_string())
}

#[cfg(test)]
mod tests {
    use super::*;
    use serde_json::json;
    use std::sync::atomic::{AtomicU64, Ordering};

    struct TempDir(PathBuf);

    impl TempDir {
        fn new(tag: &str) -> Result<Self, String> {
            static SEQ: AtomicU64 = AtomicU64::new(0);
            let n = SEQ.fetch_add(1, Ordering::Relaxed);
            let dir = std::env::temp_dir()
                .join(format!("stream-services-{tag}-{}-{n}", std::process::id()));
            std::fs::create_dir_all(&dir).map_err(|e| e.to_string())?;
            Ok(Self(dir))
        }
    }

    impl Drop for TempDir {
        fn drop(&mut self) {
            if let Err(err) =
                rightkit_fs::remove_tree(&self.0, &rightkit_fs::RemoveOptions::default())
            {
                eprintln!("stream test cleanup {}: {err}", self.0.display());
            }
        }
    }

    // rk-test: pure
    #[test]
    fn renames_legacy_playright_settings_and_legal_namespaces_for_commit() -> Result<(), String> {
        let tmp = TempDir::new("ns-migrate")?;
        let legacy_settings = json!({
            "schemaVersion": 1,
            "namespace": "playright",
            "values": { "playback.quality": "4k" },
            "revision": 5
        });
        let legacy_legal = json!({
            "schemaVersion": 1,
            "namespace": "playright-legal",
            "values": { "version": "playright-2026-10-24-v1", "acceptedAt": "2026-12-25T00:00:00Z" },
            "revision": 2
        });
        let s_bytes = serde_json::to_vec_pretty(&legacy_settings).map_err(|e| e.to_string())?;
        let l_bytes = serde_json::to_vec_pretty(&legacy_legal).map_err(|e| e.to_string())?;
        std::fs::write(tmp.0.join("settings.json"), &s_bytes).map_err(|e| e.to_string())?;
        std::fs::write(tmp.0.join("settings.json.bak"), &s_bytes).map_err(|e| e.to_string())?;
        std::fs::write(tmp.0.join("legal-receipt.json"), &l_bytes).map_err(|e| e.to_string())?;
        std::fs::write(tmp.0.join("legal-receipt.json.bak"), &l_bytes)
            .map_err(|e| e.to_string())?;

        // Open, write one setting and one receipt (proving Document::commit accepts the migrated files).
        let settings_doc = open_settings_document(&tmp.0)?;
        let before = settings_doc
            .get()
            .map_err(|e| e.to_string())?
            .ok_or("missing migrated settings")?;
        assert_eq!(before.revision, 5);
        assert_eq!(before.value["playback.quality"], json!("4k"));
        let committed_s = settings_doc
            .patch(SETTINGS_VERSION, &json!({ "trailers.off": true }), Some(5))
            .map_err(|e| e.to_string())?;
        assert_eq!(committed_s.revision, 6);

        let legal_doc = open_legal_document(&tmp.0)?;
        let before_l = legal_doc
            .get()
            .map_err(|e| e.to_string())?
            .ok_or("missing migrated receipt")?;
        assert_eq!(before_l.revision, 2);
        let committed_l = legal_doc
            .put(
                1,
                json!({ "version": "stream-2026-10-24-v1", "acceptedAt": "2026-12-27T00:00:00Z" }),
                Some(2),
            )
            .map_err(|e| e.to_string())?;
        assert_eq!(committed_l.revision, 3);

        // Reopen and read both back.
        let reopened_s = open_settings_document(&tmp.0)?
            .get()
            .map_err(|e| e.to_string())?
            .ok_or("missing reopened settings")?;
        assert_eq!(reopened_s.revision, 6);
        assert_eq!(reopened_s.value["playback.quality"], json!("4k"));
        assert_eq!(reopened_s.value["trailers.off"], json!(true));

        let reopened_l = open_legal_document(&tmp.0)?
            .get()
            .map_err(|e| e.to_string())?
            .ok_or("missing reopened receipt")?;
        assert_eq!(reopened_l.revision, 3);
        assert_eq!(reopened_l.value["version"], json!("stream-2026-10-24-v1"));

        // Any foreign namespace stays refused and is not rewritten.
        let foreign_tmp = TempDir::new("ns-foreign")?;
        let foreign = json!({
            "schemaVersion": 1,
            "namespace": "other-app",
            "values": { "x": 1 },
            "revision": 1
        });
        std::fs::write(
            foreign_tmp.0.join("settings.json"),
            serde_json::to_vec_pretty(&foreign).map_err(|e| e.to_string())?,
        )
        .map_err(|e| e.to_string())?;
        let foreign_doc = open_settings_document(&foreign_tmp.0)?;
        assert!(foreign_doc
            .patch(SETTINGS_VERSION, &json!({ "trailers.off": true }), None)
            .is_err());
        Ok(())
    }
}

//! An add-on's own configuration page, shown inside the window. Its "Install" button is a `stremio://` link to the
//! configured manifest: the link is caught here and handed to the UI, which asks the person before it installs anything. The
//! page is a stranger's: it has its own profile, reaches no app command, and may make one offer, on the host the person opened.
use std::path::{Path, PathBuf};
use std::sync::{Arc, Mutex};

use rightkit_content_views::{
    store_id, ContentViews, CreateOptions, OriginPolicy, ProfileSlot, Rect, ViewHooks, ViewSpec,
    ViewsConfig,
};
use serde_json::json;
use tauri::{AppHandle, Emitter, Wry};
use url::Url;

use crate::services_hub::MAIN;
use crate::{locked, note};

const EVENT: &str = "addon-configured";
const KEY: &str = "config";

pub struct AddonConfig {
    views: ContentViews<Wry>,
    profile_dir: PathBuf,
    host: Arc<Mutex<Option<String>>>,
    user_agent: Option<String>,
}

/// `https://host/<settings>/manifest.json` has its page at `https://host/<settings>/configure`.
fn page_of(address: &str) -> Result<Url, String> {
    let mut url = Url::parse(address).map_err(|e| format!("not an address: {e}"))?;
    if url.scheme() != "https" || url.host_str().is_none() || !url.username().is_empty() {
        return Err("an add-on's address starts with https://".into());
    }
    let path = url.path().trim_end_matches('/');
    let base = path
        .strip_suffix("/manifest.json")
        .or_else(|| path.strip_suffix("/configure"))
        .unwrap_or(path);
    let page = format!("{base}/configure");
    url.set_path(&page);
    url.set_query(None);
    url.set_fragment(None);
    Ok(url)
}

/// The manifest an install link names, when it is on the host whose page was opened.
fn offered(link: &Url, host: &str) -> Option<String> {
    let address = link.as_str().strip_prefix("stremio://")?;
    let url = Url::parse(&format!("https://{address}")).ok()?;
    (url.host_str() == Some(host) && url.path().ends_with("/manifest.json"))
        .then(|| url.to_string())
}

/// The page's one offer. Taking it forgets the host, so every later link is dropped until a page is opened again.
fn take_offer(host: &mut Option<String>, link: &Url) -> Option<String> {
    let manifest = offered(link, host.as_deref()?)?;
    *host = None;
    Some(manifest)
}

impl AddonConfig {
    pub fn new(app: &AppHandle, data_root: &Path, user_agent: Option<String>) -> Self {
        let host = Arc::new(Mutex::new(None::<String>));
        let (seen, target) = (host.clone(), app.clone());
        let hooks = ViewHooks {
            on_off_list: Arc::new(move |_, url, _| {
                let offer = take_offer(&mut locked(&seen), url);
                if let Some(manifest) = offer {
                    note(
                        "offer the configured add-on",
                        target.emit_to(MAIN, EVENT, json!({ "transportUrl": manifest })),
                    );
                }
            }),
            ..ViewHooks::default()
        };
        Self {
            views: ContentViews::new(
                app.clone(),
                ViewsConfig {
                    parent: MAIN.into(),
                    prefix: "addon-".into(),
                    popup_prefix: "addon-popup-".into(),
                    max_popups: 3,
                },
                hooks,
            ),
            profile_dir: data_root.join("profiles").join("addon-config"),
            host,
            user_agent,
        }
    }

    pub fn open(&self, address: &str, rect: Rect) -> Result<(), String> {
        let url = page_of(address)?;
        self.close()?;
        *locked(&self.host) = url.host_str().map(str::to_owned);
        self.views.create_with(
            ViewSpec {
                key: KEY.into(),
                url,
                profile: ProfileSlot {
                    data_dir: self.profile_dir.clone(),
                    store_id: store_id("addon-config"),
                },
                allow: Arc::new(|url| url.scheme() == "https"),
                policy: OriginPolicy::Enforce,
                user_agent: self.user_agent.clone(),
                popup_title: "Add-on".into(),
                background: Some(crate::services_hub::BACKGROUND),
            },
            rect,
            CreateOptions {
                strip_host_scripts: true,
                hide_until_loaded: false,
                progressive_reveal: None,
            },
        )
    }

    pub fn place(&self, rect: Rect) -> Result<(), String> {
        if self.views.exists(KEY) {
            self.views.set_rect(KEY, rect)
        } else {
            Ok(())
        }
    }

    pub fn close(&self) -> Result<(), String> {
        *locked(&self.host) = None;
        if self.views.exists(KEY) {
            self.views.close(KEY)
        } else {
            Ok(())
        }
    }
}

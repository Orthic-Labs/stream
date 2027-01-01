//! RightKit's web view policy, scoped to the app's own `main` page.
//!
//! Embedded service pages are owned by `rightkit-content-views` (which strips host scripts, tracks
//! loading and HTML5 fullscreen, and applies each service's origin policy). This small plugin
//! keeps `rightkit-tauri-shell`'s JS hardening and navigation policy scoped strictly to `main`.

use rightkit_tauri_shell::nav::{NavDecision, NavPolicy};
use rightkit_tauri_shell::{Hardening, SystemOpener};
use tauri::plugin::{Builder, TauriPlugin};
use tauri::{Url, Wry};

/// A title's trailer, framed by the page. WKWebView asks about frames as it does about the page itself, so without
/// this the Mac app hands every trailer to the system browser, which YouTube then refuses (error 153).
fn is_trailer_frame(url: &Url) -> bool {
    url.scheme() == "https"
        && url.host_str() == Some("www.youtube-nocookie.com")
        && url.path().starts_with("/embed/")
}

pub fn plugin() -> TauriPlugin<Wry> {
    let nav = NavPolicy::default();
    let script = Hardening::default().script_for(&[]);
    let guarded = format!(
        "(function () {{\n\
         var l = '';\n\
         try {{ l = String(window.__TAURI_INTERNALS__.metadata.currentWebview.label); }} catch (e) {{ l = ''; }}\n\
         var local = location.protocol === 'tauri:' || location.hostname === 'tauri.localhost' || location.hostname === '127.0.0.1' || location.hostname === 'localhost';\n\
         if (l ? l !== 'main' : !local) return;\n\
         {script}\n\
         }})();"
    );
    Builder::new("stream-main-guard")
        .js_init_script(guarded)
        .on_navigation(move |webview, url| {
            if webview.label() != crate::services_hub::MAIN {
                // Service views and their popups apply their own origin policy in `rightkit-content-views`.
                return true;
            }
            if is_trailer_frame(url) {
                return true;
            }
            match nav.decide(url) {
                NavDecision::Allow => true,
                NavDecision::External { url } => {
                    crate::note(
                        "open link",
                        rightkit_tauri_shell::opener::open_checked(&SystemOpener, &url),
                    );
                    false
                }
                NavDecision::Block => false,
            }
        })
        .build()
}

#[cfg(test)]
mod tests {
    use super::*;

    #[test]
    fn only_the_trailer_embed_stays_in_the_app() {
        let is = |u: &str| is_trailer_frame(&Url::parse(u).unwrap());
        assert!(is("https://www.youtube-nocookie.com/embed/abc?autoplay=1"));
        assert!(!is("https://www.youtube-nocookie.com/watch?v=abc"));
        assert!(!is("https://example.com/embed/abc"));
        assert!(!is("http://www.youtube-nocookie.com/embed/abc"));
    }
}

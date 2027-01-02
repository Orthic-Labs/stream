//! An add-on's own settings page, and the one manifest its install link may offer. The page is a stranger's: the app
//! shows it in a view of its own that reaches no app command, and hands every address the view refuses to
//! [`take_offer`].

use url::Url;

use crate::{parse_transport_url, Result, StremioError};

/// `https://host/<settings>/manifest.json` has its page at `https://host/<settings>/configure`.
pub fn configure_page(address: &str) -> Result<Url> {
    let refused = |why: String| StremioError::new("invalid_addon_url", why);
    let mut url = Url::parse(address).map_err(|e| refused(format!("not an address: {e}")))?;
    if url.scheme() != "https"
        || url.host_str().is_none()
        || !url.username().is_empty()
        || url.password().is_some()
    {
        return Err(refused("an add-on's address starts with https://".into()));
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
    if link.scheme() != "stremio" {
        return None;
    }
    let url = parse_transport_url(link.as_str()).ok()?;
    (url.host_str() == Some(host)).then(|| url.to_string())
}

/// The page's one offer. `host` is the host of the page that is open; taking the offer forgets it, so every later link
/// is dropped until a page is opened again. A link that is refused does not use the offer up.
pub fn take_offer(host: &mut Option<String>, link: &Url) -> Option<String> {
    let manifest = offered(link, host.as_deref()?)?;
    *host = None;
    Some(manifest)
}

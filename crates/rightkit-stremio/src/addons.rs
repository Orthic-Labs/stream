//! Which add-on URLs may be installed, typed by the user or taken from the account.

use url::Url;

use crate::{Result, StremioError};

/// Validate an add-on URL from the user: https and ending in `/manifest.json`.
pub fn parse_transport_url(raw: &str) -> Result<Url> {
    let raw = raw.trim();
    // stremio:// links are the same add-on over https.
    let normalised = raw
        .strip_prefix("stremio://")
        .map(|rest| format!("https://{rest}"));
    let url = Url::parse(normalised.as_deref().unwrap_or(raw))
        .map_err(|e| StremioError::new("invalid_addon_url", e.to_string()))?;
    if url.scheme() != "https" {
        return Err(StremioError::new(
            "invalid_addon_url",
            "add-on URLs must use https",
        ));
    }
    if !url.path().ends_with("/manifest.json") {
        return Err(StremioError::new(
            "invalid_addon_url",
            "add-on URLs end in /manifest.json",
        ));
    }
    if url.username() != "" || url.password().is_some() {
        return Err(StremioError::new(
            "invalid_addon_url",
            "add-on URLs carry no user info",
        ));
    }
    Ok(url)
}

/// The add-ons of an account's collection that may be installed: the rule of a URL the user types, no more than
/// `limit`. `url` points at an item's transport URL, which is replaced by the normalised one.
pub fn adoptable<T>(collection: Vec<T>, limit: usize, url: impl Fn(&mut T) -> &mut Url) -> Vec<T> {
    collection
        .into_iter()
        .filter_map(|mut item| {
            let transport_url = url(&mut item);
            *transport_url = parse_transport_url(transport_url.as_str()).ok()?;
            Some(item)
        })
        .take(limit)
        .collect()
}

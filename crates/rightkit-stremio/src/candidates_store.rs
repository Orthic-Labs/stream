//! The streams listed this run, by the opaque id the app holds.

use std::collections::HashMap;

use serde_json::Value;
use url::Url;

use crate::streams::random_id;
use crate::{candidate_view, classify_stream, Candidate, Result, StremioError};

/// A limit for [`Candidates::make_room`] that bounds the memory repeated listings hold.
pub const DEFAULT_CANDIDATES_CAP: usize = 1000;

/// A listed stream: what it plays, the add-on's own stream record and the add-on that listed it.
pub struct Listed {
    pub candidate: Candidate,
    pub raw: Value,
    pub addon_url: Url,
}

/// The listed streams. A stream gets in only through [`Candidates::list`], which classifies it.
#[derive(Default)]
pub struct Candidates(HashMap<String, Listed>);

impl Candidates {
    /// Call once before a list goes in: the older lists are dropped once `limit` candidates are held, so every id of
    /// the new list can be played.
    pub fn make_room(&mut self, limit: usize) {
        if self.0.len() >= limit {
            self.0.clear();
        }
    }

    /// Keep one stream as the add-on described it. Returns its id and the view the app gets, which carries no URL.
    pub fn list(
        &mut self,
        addon_name: &str,
        addon_url: &Url,
        raw: Value,
    ) -> Result<(String, Value)> {
        let candidate = classify_stream(&raw);
        let id = random_id()?;
        let view = candidate_view(&id, addon_name, &raw, &candidate);
        self.0.insert(
            id.clone(),
            Listed {
                candidate,
                raw,
                addon_url: addon_url.clone(),
            },
        );
        Ok((id, view))
    }

    pub fn get(&self, id: &str) -> Result<&Listed> {
        self.0
            .get(id)
            .ok_or_else(|| StremioError::new("unknown_candidate", "no candidate with that id"))
    }
}

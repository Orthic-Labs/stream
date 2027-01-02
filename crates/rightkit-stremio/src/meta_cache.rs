//! Bounded in-memory cache for fetched item metadata, keyed by `(kind, id)`.
//!
//! Avoids re-fetching full metadata over HTTPS while capping resident heap memory
//! with deterministic oldest-entry eviction.

use std::collections::{HashMap, VecDeque};

/// Default maximum number of metadata entries kept in memory.
pub const DEFAULT_META_CACHE_CAP: usize = 32;

/// Bounded FIFO cache keyed by `(kind, id)`.
#[derive(Debug, Clone)]
pub struct MetaCache<V = serde_json::Value> {
    cap: usize,
    entries: HashMap<(String, String), V>,
    order: VecDeque<(String, String)>,
}

impl<V> Default for MetaCache<V> {
    fn default() -> Self {
        Self::new(DEFAULT_META_CACHE_CAP)
    }
}

impl<V> MetaCache<V> {
    /// Create a cache holding at most `cap` entries (minimum 1).
    pub fn new(cap: usize) -> Self {
        let cap = cap.max(1);
        Self {
            cap,
            entries: HashMap::with_capacity(cap),
            order: VecDeque::with_capacity(cap),
        }
    }

    pub fn capacity(&self) -> usize {
        self.cap
    }

    pub fn len(&self) -> usize {
        self.entries.len()
    }

    pub fn is_empty(&self) -> bool {
        self.entries.is_empty()
    }

    pub fn get(&self, kind: &str, id: &str) -> Option<&V> {
        self.entries.get(&(kind.to_owned(), id.to_owned()))
    }

    /// Insert or replace `(kind, id)`, evicting the oldest entry if the cache is at capacity.
    pub fn insert(&mut self, kind: String, id: String, value: V) {
        let key = (kind, id);
        if let Some(slot) = self.entries.get_mut(&key) {
            *slot = value;
            return;
        }
        while self.entries.len() >= self.cap {
            if let Some(oldest) = self.order.pop_front() {
                self.entries.remove(&oldest);
            } else {
                break;
            }
        }
        self.order.push_back(key.clone());
        self.entries.insert(key, value);
    }

    pub fn clear(&mut self) {
        self.entries.clear();
        self.order.clear();
    }
}

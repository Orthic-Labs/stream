//! Mini mode: the window becomes small, stays above other windows and sits in a corner of its screen. A button and a
//! system-wide shortcut turn it on and off. It has no title bar until the pointer is over it. Leaving it puts the window back where it was, and remembers the small one's
//! size and corner for the next time.

use std::path::{Path, PathBuf};
use std::sync::atomic::{AtomicBool, Ordering};
use std::sync::Mutex;
use std::time::Duration;

use serde::{Deserialize, Serialize};
use tauri::{AppHandle, Emitter, LogicalSize, Manager, PhysicalPosition, PhysicalSize};

use crate::player::Player;
use crate::services_hub::{MAIN, VIEW_PREFIX};
use crate::{locked, note};

/// Tells the UI, whoever asked for the change.
const EVENT: &str = "mini-mode";
/// Whether the pointer is over the small window. A service page covers the app's own, so only the shell can see it.
const HOVER_EVENT: &str = "mini-hover";
const HOVER_POLL: Duration = Duration::from_millis(150);
/// Pages whose picture does not fill a small window by itself.
const FILLED: [&str; 2] = ["youtube", "youtube-music"];
const FILL: &str = include_str!("../resources/mini_fill.js");
const UNFILL: &str = "window.__streamMini&&window.__streamMini()";
/// The same keys on both systems.
const SHORTCUT: &str = "ctrl+alt+s";

/// Logical pixels: a 16:9 picture.
const SIZE: LogicalSize<f64> = LogicalSize::new(480.0, 270.0);
const SMALLEST: LogicalSize<f64> = LogicalSize::new(320.0, 180.0);
/// Equal to `minWidth` and `minHeight` in tauri.conf.json.
const NORMAL_SMALLEST: LogicalSize<f64> = LogicalSize::new(960.0, 560.0);
const MARGIN: f64 = 16.0;

struct Before {
    position: PhysicalPosition<i32>,
    size: PhysicalSize<u32>,
    maximized: bool,
}

/// How the small window was left. Logical pixels.
#[derive(Clone, Copy, Debug, PartialEq, Serialize, Deserialize)]
struct Place {
    width: f64,
    height: f64,
    right: bool,
    bottom: bool,
}

const FIRST: Place = Place {
    width: SIZE.width,
    height: SIZE.height,
    right: true,
    bottom: true,
};

impl Place {
    /// A size from a file is held to what the window can be.
    fn size(self) -> LogicalSize<f64> {
        let fit = |v: f64, least: f64, most: f64| {
            if v.is_finite() {
                v.clamp(least, most)
            } else {
                least
            }
        };
        LogicalSize::new(
            fit(self.width, SMALLEST.width, NORMAL_SMALLEST.width),
            fit(self.height, SMALLEST.height, NORMAL_SMALLEST.height),
        )
    }
}

pub struct Mini {
    /// Readable from the main thread, which must not wait for `before`.
    on: AtomicBool,
    before: Mutex<Option<Before>>,
    file: PathBuf,
    /// False when another program owns the shortcut.
    has_shortcut: AtomicBool,
}

/// The chosen corner of a work area, `margin` away from its edges.
fn corner(
    place: Place,
    area: PhysicalPosition<i32>,
    size: PhysicalSize<u32>,
    window: PhysicalSize<u32>,
    margin: i32,
) -> PhysicalPosition<i32> {
    let along = |far: bool, start: i32, length: u32, own: u32| {
        let room = length.saturating_sub(own) as i32;
        start
            + if far {
                (room - margin).max(0)
            } else {
                margin.min(room)
            }
    };
    PhysicalPosition::new(
        along(place.right, area.x, size.width, window.width),
        along(place.bottom, area.y, size.height, window.height),
    )
}

fn inside(at: (f64, f64), start: PhysicalPosition<i32>, size: PhysicalSize<u32>) -> bool {
    let (x, y) = (at.0 - f64::from(start.x), at.1 - f64::from(start.y));
    x >= 0.0 && y >= 0.0 && x < f64::from(size.width) && y < f64::from(size.height)
}

fn pointer_over(app: &AppHandle) -> Option<bool> {
    let window = app.get_window(MAIN)?;
    let at = app.cursor_position().ok()?;
    let start = window.outer_position().ok()?;
    Some(inside((at.x, at.y), start, window.outer_size().ok()?))
}

/// Tell the UI each time the pointer comes over the small window or leaves it, for as long as it is small.
fn watch_pointer(app: AppHandle) {
    tauri::async_runtime::spawn(async move {
        let mut over = false;
        while app.state::<Mini>().is_on() {
            if let Some(now) = pointer_over(&app) {
                if now != over {
                    over = now;
                    note(
                        "tell the UI about the pointer",
                        app.emit_to(MAIN, HOVER_EVENT, over),
                    );
                }
            }
            tokio::time::sleep_until(tokio::time::Instant::now() + HOVER_POLL).await;
        }
    });
}

/// Put the service pages' pictures in step with mini mode. Also for a page that loaded while it is on.
pub fn fill_pages(app: &AppHandle) {
    let Some(mini) = app.try_state::<Mini>() else {
        return;
    };
    let script = if mini.is_on() { FILL } else { UNFILL };
    for id in FILLED {
        if let Some(view) = app.get_webview(&format!("{VIEW_PREFIX}{id}")) {
            note("fit the page to mini mode", view.eval(script));
        }
    }
}

/// Whether the middle of a window lies in the far half of its screen.
fn far_half(start: i32, length: u32, window: i32, own: u32) -> bool {
    i64::from(window) * 2 + i64::from(own) > i64::from(start) * 2 + i64::from(length)
}

/// Ask the system for the shortcut. Another program may own it: the button still works then.
pub fn listen(app: &AppHandle) {
    let target = app.clone();
    let toggle = move || {
        let app = target.clone();
        tauri::async_runtime::spawn(async move {
            note("mini mode shortcut", app.state::<Mini>().toggle(&app));
        });
    };
    let registered = register(toggle);
    app.state::<Mini>()
        .has_shortcut
        .store(registered.is_ok(), Ordering::SeqCst);
    note("register the mini mode shortcut", registered);
}

fn register(toggle: impl Fn() + Send + 'static) -> Result<(), String> {
    let chord = rightkit_hotkeys::parse_chord(SHORTCUT).map_err(|e| format!("{e:?}"))?;
    #[cfg(windows)]
    let keys = {
        let keys = rightkit_hotkeys::windows::GlobalHotkeys::new(move |_| toggle())?;
        keys.register(&chord).map_err(|e| e.message())?;
        keys
    };
    #[cfg(target_os = "macos")]
    let keys = {
        use rightkit_hotkeys::macos::global::{GlobalHotkeys, HotkeyState};
        let mut keys = GlobalHotkeys::new(move |_, state| {
            if state == HotkeyState::Pressed {
                toggle();
            }
        })
        .map_err(|status| format!("OSStatus {status}"))?;
        keys.register(&chord).map_err(|e| e.message())?;
        keys
    };
    // Kept for as long as the app runs; the system releases it when the process ends.
    std::mem::forget(keys);
    Ok(())
}

impl Mini {
    pub fn new(data_root: &Path) -> Self {
        Self {
            on: AtomicBool::new(false),
            before: Mutex::new(None),
            file: data_root.join("shell").join("mini.json"),
            has_shortcut: AtomicBool::new(false),
        }
    }

    fn place(&self) -> Place {
        std::fs::read_to_string(&self.file)
            .ok()
            .and_then(|text| serde_json::from_str(&text).ok())
            .unwrap_or(FIRST)
    }

    fn remember(&self, place: Place) -> Result<(), String> {
        let bytes = serde_json::to_vec(&place).map_err(|e| e.to_string())?;
        rightkit_fs::atomic_write_private(&self.file, &bytes).map_err(|e| e.to_string())
    }

    pub fn is_on(&self) -> bool {
        self.on.load(Ordering::SeqCst)
    }

    pub fn has_shortcut(&self) -> bool {
        self.has_shortcut.load(Ordering::SeqCst)
    }

    pub fn toggle(&self, app: &AppHandle) -> Result<(), String> {
        let on = locked(&self.before).is_none();
        self.set(app, on)
    }

    pub fn set(&self, app: &AppHandle, on: bool) -> Result<(), String> {
        let mut before = locked(&self.before);
        if before.is_some() == on {
            return Ok(());
        }
        // A window with a service page in it is a `Window`, not a `WebviewWindow`.
        let window = app.get_window(MAIN).ok_or("the main window is missing")?;
        let text = |e: tauri::Error| e.to_string();
        if on {
            let saved = Before {
                maximized: window.is_maximized().map_err(text)?,
                position: window.outer_position().map_err(text)?,
                size: window.inner_size().map_err(text)?,
            };
            if window.is_fullscreen().map_err(text)? {
                window.set_fullscreen(false).map_err(text)?;
            }
            if saved.maximized {
                window.unmaximize().map_err(text)?;
            }
            window.set_min_size(Some(SMALLEST)).map_err(text)?;
            let place = self.place();
            window.set_size(place.size()).map_err(text)?;
            if let Some(screen) = window.current_monitor().map_err(text)? {
                let scale = screen.scale_factor();
                let area = screen.work_area();
                window
                    .set_position(corner(
                        place,
                        area.position,
                        area.size,
                        place.size().to_physical(scale),
                        (MARGIN * scale) as i32,
                    ))
                    .map_err(text)?;
            }
            window.set_always_on_top(true).map_err(text)?;
            *before = Some(saved);
        } else if let Some(saved) = before.take() {
            if let Some(screen) = window.current_monitor().map_err(text)? {
                let area = screen.work_area();
                let at = window.outer_position().map_err(text)?;
                let own = window.inner_size().map_err(text)?;
                let size = own.to_logical::<f64>(screen.scale_factor());
                let place = Place {
                    width: size.width,
                    height: size.height,
                    right: far_half(area.position.x, area.size.width, at.x, own.width),
                    bottom: far_half(area.position.y, area.size.height, at.y, own.height),
                };
                note("remember the small window", self.remember(place));
            }
            window.set_always_on_top(false).map_err(text)?;
            window.set_min_size(Some(NORMAL_SMALLEST)).map_err(text)?;
            window.set_size(saved.size).map_err(text)?;
            window.set_position(saved.position).map_err(text)?;
            if saved.maximized {
                window.maximize().map_err(text)?;
            }
        }
        self.on.store(on, Ordering::SeqCst);
        fill_pages(app);
        if on {
            watch_pointer(app.clone());
        }
        // On the Mac the picture is in the player's own window, so that one stays above too.
        if let Some(player) = app.try_state::<Player>() {
            note("keep the player above", player.keep_above(on));
        }
        note("tell the UI about mini mode", app.emit_to(MAIN, EVENT, on));
        Ok(())
    }
}

#[cfg(test)]
mod tests {
    use super::*;

    // rk-test: pure
    #[test]
    fn it_sits_in_the_corner_and_never_leaves_the_screen() {
        let window = PhysicalSize::new(480, 310);
        let at = |x, y, w, h| {
            corner(
                FIRST,
                PhysicalPosition::new(x, y),
                PhysicalSize::new(w, h),
                window,
                16,
            )
        };
        assert_eq!(at(0, 0, 1920, 1040), PhysicalPosition::new(1424, 714));
        assert_eq!(at(-1920, 100, 1920, 1080), PhysicalPosition::new(-496, 854));
        assert_eq!(at(0, 0, 400, 300), PhysicalPosition::new(0, 0));
        let top_left = Place {
            right: false,
            bottom: false,
            ..FIRST
        };
        let area = (PhysicalPosition::new(100, 0), PhysicalSize::new(1920, 1040));
        assert_eq!(
            corner(top_left, area.0, area.1, window, 16),
            PhysicalPosition::new(116, 16)
        );
    }

    // rk-test: pure
    #[test]
    fn the_nearest_corner_and_a_sane_size_are_remembered() {
        assert!(far_half(0, 1920, 1424, 480));
        assert!(!far_half(0, 1920, 100, 480));
        assert!(far_half(-1920, 1920, -496, 480));
        let odd = Place {
            width: f64::NAN,
            height: 9e9,
            ..FIRST
        };
        assert_eq!(odd.size(), LogicalSize::new(320.0, 560.0));
        assert_eq!(FIRST.size(), SIZE);
    }

    // rk-test: pure
    #[test]
    fn the_pointer_is_over_the_window_only_inside_its_edges() {
        let (start, size) = (PhysicalPosition::new(-500, 10), PhysicalSize::new(480, 270));
        assert!(inside((-500.0, 10.0), start, size));
        assert!(inside((-21.0, 279.0), start, size));
        assert!(!inside((-20.0, 100.0), start, size));
        assert!(!inside((-300.0, 9.0), start, size));
    }
}

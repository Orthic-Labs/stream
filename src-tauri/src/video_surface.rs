//! Native child window (Windows HWND) or view (macOS NSOpenGLView) inside the main window that
//! in-process libmpv renders into. It sits above the shell page in the video rectangle the UI reports;
//! the transport controls are laid out outside that rectangle. Created, placed and destroyed on the UI thread.

use std::sync::atomic::{AtomicIsize, Ordering};
use std::sync::Arc;

use rightkit_content_views::Rect;
use tauri::{AppHandle, Manager};

pub struct Surface {
    handle: Arc<AtomicIsize>,
}

impl Surface {
    pub fn create(app: &AppHandle) -> Result<Self, String> {
        let (tx, rx) = std::sync::mpsc::channel();
        let app_handle = app.clone();
        app.run_on_main_thread(move || {
            let made = (|| {
                let window = app_handle
                    .get_window(crate::services_hub::MAIN)
                    .ok_or_else(|| "main window is missing".to_string())?;
                #[cfg(windows)]
                let parent = window.hwnd().map_err(|e| e.to_string())?.0 as isize;
                #[cfg(target_os = "macos")]
                let parent = window.ns_view().map_err(|e| e.to_string())? as isize;
                rightkit_mpv::surface::create_child(parent).map_err(|e| e.to_string())
            })();
            if let Err(unsent) = tx.send(made) {
                // The caller stopped waiting, so nobody owns this surface: destroy it here instead of leaking it.
                if let Ok(handle) = unsent.0 {
                    crate::note(
                        "destroy orphaned video surface",
                        rightkit_mpv::surface::destroy(handle),
                    );
                }
            }
        })
        .map_err(|e| e.to_string())?;
        let handle = rx
            .recv_timeout(std::time::Duration::from_secs(5))
            .map_err(|_| "video surface was not created".to_string())??;
        Ok(Self {
            handle: Arc::new(AtomicIsize::new(handle)),
        })
    }

    pub fn handle(&self) -> i64 {
        self.handle.load(Ordering::SeqCst) as i64
    }

    pub fn set_rect(&self, app: &AppHandle, rect: Rect) {
        let Some(window) = app.get_window(crate::services_hub::MAIN) else {
            return;
        };
        let scale = window.scale_factor().unwrap_or(1.0);
        let handle = self.handle.clone();
        crate::note(
            "move video surface",
            app.run_on_main_thread(move || {
                let h = handle.load(Ordering::SeqCst);
                if h == 0 {
                    return;
                }
                crate::note(
                    "place video surface",
                    rightkit_mpv::surface::place(
                        h,
                        (rect.x * scale).round() as i32,
                        (rect.y * scale).round() as i32,
                        (rect.width * scale).round().max(1.0) as i32,
                        (rect.height * scale).round().max(1.0) as i32,
                    ),
                );
            }),
        );
    }

    pub fn destroy(self, app: &AppHandle) {
        let handle = self.handle.clone();
        crate::note(
            "destroy video surface",
            app.run_on_main_thread(move || {
                let h = handle.swap(0, Ordering::SeqCst);
                if h != 0 {
                    crate::note("destroy video surface", rightkit_mpv::surface::destroy(h));
                }
            }),
        );
    }
}

//! How the app starts. The shipped program calls [`crate::run`]. The unpublished `stream-dev`
//! crate calls [`start`] with an extension, so test and QA code never enter the shipped program.

use std::path::PathBuf;

use rightkit_tauri_shell::single_instance_host::hold_with_options;
use rightkit_tauri_shell::startup_extension;
use rightkit_tauri_shell::{ClaimOptions, SingleInstanceGuard};

/// The seam and the shipped program's empty extension are the shell's.
pub use rightkit_tauri_shell::startup_extension::{
    Builder, NoExtension, Presentation, StartupExtension,
};

/// Start the app and return when it ends. The first call wins.
pub fn start(extension: &dyn StartupExtension) -> Result<(), Box<dyn std::error::Error>> {
    if !startup_extension::begin_session(extension) {
        return Ok(());
    }
    crate::run_with(extension)
}

/// The shipped app's data folder, settled without opening a store in it.
pub fn data_folder() -> Result<PathBuf, String> {
    stream_protocol::app_folder()
}

/// Hold the shipped app's single-instance claim until the guard is dropped.
pub fn hold_single_instance() -> Result<SingleInstanceGuard, String> {
    hold_with_options(
        stream_protocol::PROFILE,
        claim_options(),
        "Stream is running",
    )
}

/// A test profile claims nothing of the installed app.
fn claim_options() -> ClaimOptions {
    if cfg!(feature = "test-profile") {
        ClaimOptions::default()
    } else {
        ClaimOptions::with_legacy("com.orthiclabs.stream").holding_legacy()
    }
}

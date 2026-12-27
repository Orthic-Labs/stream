#![cfg_attr(windows, windows_subsystem = "windows")]

use std::path::{Path, PathBuf};

use rightkit_qa_host::app_data::{created, webview_root};
use rightkit_qa_host::{run_session, OwnerSession, QaApp};
use rightkit_tauri_shell::SingleInstanceGuard;
use stream::startup::{self, Builder, Presentation, StartupExtension};

const BUNDLE_ID: &str = "com.orthiclabs.stream";

struct StreamApp;

fn data_folder() -> PathBuf {
    startup::data_folder().unwrap_or_else(|error| {
        eprintln!("stream-dev: {error}");
        std::process::exit(3);
    })
}

impl QaApp for StreamApp {
    const NAME: &'static str = "Stream";
    const LIVE_PROGRAM: &'static str = "stream";
    const DEV_PROGRAM: &'static str = "stream-dev";
    const HELPERS: &'static [&'static str] = &["stream-engine", "stream-server"];
    type Instance = SingleInstanceGuard;

    fn use_production_data() {
        let _ = data_folder();
    }

    /// Stream's own app folder (`<suite>/stream`, containing `data/`, profiles, settings,
    /// legal receipt, shell state, logs, and stream cache) plus the platform WebView storage
    /// (`%LOCALAPPDATA%\com.orthiclabs.stream` on Windows, `~/Library/WebKit/com.orthiclabs.stream`
    /// on macOS). Missing folders are created first so a clean machine is also undone on restore.
    fn data_roots() -> Vec<PathBuf> {
        let data = data_folder();
        let web = webview_root(BUNDLE_ID).unwrap_or_else(|error| {
            eprintln!("stream-dev: {error}");
            std::process::exit(3);
        });
        created(vec![data, web]).unwrap_or_else(|error| {
            eprintln!("stream-dev: {error}");
            std::process::exit(3);
        })
    }

    fn recovery_folder() -> PathBuf {
        data_folder().with_file_name("stream.qa-recovery")
    }

    fn data_key() -> Result<String, String> {
        Ok(String::new())
    }

    /// Constant sentinel so session copies are cleaned up after verified restore rather than
    /// accumulating beside the owner's data.
    fn newest_work(_root: &Path) -> Option<i64> {
        Some(0)
    }

    fn hold_single_instance() -> Result<SingleInstanceGuard, String> {
        startup::hold_single_instance()
    }
}

struct DevEntry {
    session: OwnerSession,
}

impl StartupExtension for DevEntry {
    fn attach(&self, builder: Builder) -> Builder {
        builder.plugin(rightkit_control::builder::<tauri::Wry>("stream").build())
    }

    fn presentation(&self) -> Option<Presentation> {
        Some(Presentation {
            hidden: self.session.hidden,
            pill_capturable: false,
        })
    }
}

fn main() {
    run_session::<StreamApp, ()>(
        || Ok(()),
        |session| {
            if let Err(error) = startup::start(&DevEntry { session }) {
                eprintln!("stream-dev: {error}");
                std::process::exit(1);
            }
        },
    );
}

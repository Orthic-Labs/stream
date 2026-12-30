#![cfg_attr(windows, windows_subsystem = "windows")]

use std::path::{Path, PathBuf};

use rightkit_qa_host::app_data::{created, webview_root};
use rightkit_qa_host::{run_session, OwnerSession, QaApp};
use rightkit_tauri_shell::SingleInstanceGuard;
use stream::startup::{self, Builder, Presentation, StartupExtension};
use stream_engine::Keys;

const BUNDLE_ID: &str = "com.orthiclabs.stream";

/// `stream-dev --qa-engine <folder> [engine words]`: the engine's command line on a tester's scratch folder, with no key
/// store. It is the engine journey's private entry and never opens the owner's data or keys.
const ENGINE_FLAG: &str = "--qa-engine";
/// The scratch folder's name starts with this, it sits in the temporary folder and it holds the marker file.
const SCRATCH_PREFIX: &str = "stream-qa-engine-";
const SCRATCH_MARKER: &str = ".stream-qa-engine";

/// `<folder>/data`, or a refusal when `folder` is not a tester's own scratch folder.
fn scratch_data(folder: &Path) -> Result<PathBuf, String> {
    let real = |path: &Path| {
        std::fs::canonicalize(path).map_err(|error| format!("{}: {error}", path.display()))
    };
    let root = real(folder)?;
    let named = root
        .file_name()
        .and_then(|name| name.to_str())
        .is_some_and(|name| name.starts_with(SCRATCH_PREFIX));
    if !named
        || root.parent() != Some(real(&std::env::temp_dir())?.as_path())
        || !root.join(SCRATCH_MARKER).is_file()
    {
        return Err(
            "the engine tester takes only its own marked folder in the temporary folder".into(),
        );
    }
    let data = folder.join("data");
    std::fs::create_dir_all(&data).map_err(|error| format!("{}: {error}", data.display()))?;
    if real(&data)? != root.join("data") {
        return Err("the engine tester's data folder leads elsewhere".into());
    }
    Ok(data)
}

fn engine(args: &[String]) {
    let Some(folder) = args.get(1).map(PathBuf::from) else {
        eprintln!("stream-dev: {ENGINE_FLAG} needs the tester's scratch folder");
        std::process::exit(3);
    };
    // The shipped engine makes this decision before it opens a store.
    stream_protocol::init();
    stream_engine::run(
        args.iter().skip(2).cloned().collect(),
        move || scratch_data(&folder),
        Keys::Unused,
    );
}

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
        builder.plugin(rightkit_qa_host::builder::<tauri::Wry>("stream").build())
    }

    fn presentation(&self) -> Option<Presentation> {
        Some(Presentation {
            hidden: self.session.hidden,
            pill_capturable: false,
        })
    }
}

fn main() {
    let args: Vec<String> = std::env::args().skip(1).collect();
    if args.first().map(String::as_str) == Some(ENGINE_FLAG) {
        engine(&args);
        return;
    }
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

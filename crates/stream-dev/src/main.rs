#![cfg_attr(windows, windows_subsystem = "windows")]

use std::path::{Path, PathBuf};

use rightkit_fs::{remove_tree, RemoveOptions};
use rightkit_qa_host::app_data::webview_root;
use rightkit_qa_host::{isolated, OwnerSession};
use stream::startup::{self, Builder, Presentation, StartupExtension};
use stream_engine::Keys;

/// `stream-dev --qa-engine <folder> [engine words]`: the engine's command line on a tester's scratch folder, with no key
/// store. It is the engine journey's private entry and never opens the owner's data or keys.
const ENGINE_FLAG: &str = "--qa-engine";
/// The scratch folder's name starts with this, it sits in the temporary folder and it holds the marker file.
const SCRATCH_PREFIX: &str = "stream-qa-engine-";
const SCRATCH_MARKER: &str = ".stream-qa-engine";
/// `stream-dev --qa-migrate <folder> legacy|legacy-running|credentials|webkit`: one run of a one-time migration with every
/// path under a tester's scratch folder. It is never in the shipped app and never touches a real user folder or key store.
const MIGRATE_FLAG: &str = "--qa-migrate";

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

fn migrate(args: &[String]) {
    let (Some(folder), Some(step)) = (args.get(1).map(PathBuf::from), args.get(2)) else {
        eprintln!("stream-dev: {MIGRATE_FLAG} needs the tester's scratch folder and a step");
        std::process::exit(3);
    };
    let data = match scratch_data(&folder) {
        Ok(data) => data,
        Err(error) => {
            eprintln!("stream-dev: {error}");
            std::process::exit(3);
        }
    };
    let outcome = stream_protocol::qa::migrate(&folder, step);
    let pending = stream_protocol::credentials_migration_pending(&data);
    match outcome {
        Ok(migrated) => println!(r#"{{"migrated":{migrated},"credentialsPending":{pending}}}"#),
        Err(error) => {
            println!(r#"{{"credentialsPending":{pending}}}"#);
            eprintln!("stream-dev: {error}");
            std::process::exit(1);
        }
    }
}

struct DevEntry {
    session: OwnerSession,
}

impl StartupExtension for DevEntry {
    fn attach(&self, builder: Builder) -> Builder {
        rightkit_qa_host::builder::<tauri::Wry>("stream").attach_in_owner_session(builder)
    }

    fn presentation(&self) -> Option<Presentation> {
        Some(Presentation {
            hidden: self.session.hidden,
            pill_capturable: false,
        })
    }
}

/// Empty the test profile, so a session starts as a first run: its app folder and its web storage. A folder that is not
/// named for the test profile is never touched.
fn fresh_profile() -> Result<(), String> {
    let folders = [
        startup::data_folder()?,
        webview_root(stream_protocol::CREDENTIAL_NAMESPACE)?,
    ];
    let names = [
        stream_protocol::PROFILE,
        stream_protocol::CREDENTIAL_NAMESPACE,
    ];
    for (folder, name) in folders.iter().zip(names) {
        if folder.file_name().and_then(|n| n.to_str()) != Some(name) || !name.ends_with("test") {
            return Err(format!("{} is not the test profile", folder.display()));
        }
        if !folder.is_dir() {
            continue;
        }
        let inside = RemoveOptions::new().contents_only(true);
        let removed = remove_tree(folder, &inside).map_err(|error| error.to_string())?;
        if removed.retained > 0 {
            return Err(format!("{} could not be emptied", folder.display()));
        }
    }
    Ok(())
}

fn main() {
    let args: Vec<String> = std::env::args().skip(1).collect();
    if args.first().map(String::as_str) == Some(ENGINE_FLAG) {
        engine(&args);
        return;
    }
    if args.first().map(String::as_str) == Some(MIGRATE_FLAG) {
        migrate(&args);
        return;
    }
    if let Some(answer) = isolated::restore_answer(args.iter().cloned()) {
        println!("{answer}");
        return;
    }
    let args: Vec<&str> = args.iter().map(String::as_str).collect();
    let fresh = match args.as_slice() {
        ["--qa-restart"] => {
            println!(r#"{{"restart":true}}"#);
            return;
        }
        ["--qa-session"] => true,
        ["--qa-session-again"] => false,
        _ => isolated::or_exit(
            "stream-dev",
            Err("only `right-ctl qa open` starts this program".to_string()),
        ),
    };
    let session = isolated::admit_or_exit("stream-dev");
    if fresh {
        isolated::or_exit("stream-dev", fresh_profile());
    }
    if let Err(error) = startup::start(&DevEntry { session }) {
        eprintln!("stream-dev: {error}");
        std::process::exit(1);
    }
}

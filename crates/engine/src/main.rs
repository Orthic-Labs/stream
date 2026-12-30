//! The `stream-engine` program: the engine's command line on the app's own data. See the library for the contract.
use stream_engine::{run, Keys};
use stream_protocol::app_data_root;

fn main() {
    // `app_data_root` makes the process-wide release-or-test decision first (rightkit_roots::mode), before any store opens.
    run(
        std::env::args().skip(1).collect(),
        app_data_root,
        Keys::System,
    );
}

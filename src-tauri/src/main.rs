// Unconditional: the installed app must not open a console window. The attribute only has an effect on Windows targets.
#![windows_subsystem = "windows"]

#[cfg(feature = "test-profile")]
compile_error!("test-profile is for stream-dev; the shipped app never uses it");

fn main() -> Result<(), Box<dyn std::error::Error>> {
    stream::run()
}

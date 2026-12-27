fn main() {
    println!("cargo:rerun-if-changed=windows/app.manifest");
    // Embed Common Controls v6 + longPathAware on MSVC so stream-dev handles deep WebView2 CacheStorage paths.
    if cfg!(target_env = "msvc") {
        let dir = env!("CARGO_MANIFEST_DIR");
        println!("cargo:rustc-link-arg-bins=/MANIFEST:EMBED");
        println!("cargo:rustc-link-arg-bins=/MANIFESTINPUT:{dir}/windows/app.manifest");
    }
}

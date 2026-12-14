fn main() {
    let target_os = std::env::var("CARGO_CFG_TARGET_OS").unwrap_or_default();
    if target_os == "windows" {
        let mut res = winres::WindowsResource::new();
        res.set_icon("../../assets/panj_icon.ico");
        res.set("ProductName", "Panj");
        res.set("FileDescription", "Panj — Slovenski AI agent");
        res.set("CompanyName", "Panj");
        res.set("LegalCopyright", "Copyright (c) 2026 Panj.");
        res.set("FileVersion", "0.1.0.0");
        res.set("ProductVersion", "0.1.0.0");
        res.set("OriginalFilename", "Panj.exe");
        res.set("InternalName", "Panj");

        let target_env = std::env::var("CARGO_CFG_TARGET_ENV").unwrap_or_default();
        if target_env == "gnu" {
            res.set_windres_path("x86_64-w64-mingw32-windres");
        }

        res.compile().expect("Failed to compile Windows icon/version resources");
    }
}

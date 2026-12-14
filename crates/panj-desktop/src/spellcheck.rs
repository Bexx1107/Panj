use serde_json::{Value, json};
use std::error::Error;
use std::ffi::OsStr;
use std::fs;
use std::io::Read;
use std::os::windows::ffi::OsStrExt;
use std::path::Path;
use std::sync::mpsc;
use webview2_com::{
    CoreWebView2EnvironmentOptions, CreateCoreWebView2EnvironmentCompletedHandler,
    Microsoft::Web::WebView2::Win32::{
        CreateCoreWebView2EnvironmentWithOptions, ICoreWebView2Environment,
        ICoreWebView2EnvironmentOptions,
    },
};
use windows::{
    Win32::{
        Foundation::{E_POINTER, E_UNEXPECTED},
        System::Com::{COINIT_APARTMENTTHREADED, CoInitializeEx},
    },
    core::{HSTRING, PCWSTR},
};

pub const BROWSER_ARGS: &str =
    "--disable-features=msWebOOUI,msPdfOOUI,msSmartScreenProtection,WinUseBrowserSpellChecker";

const SL_BDIC_NAME: &str = "sl-SI-3-0.bdic";
const SL_BDIC_URL: &str = "https://redirector.gvt1.com/edgedl/chrome/dict/sl-si-3-0.bdic";

#[link(name = "urlmon")]
unsafe extern "system" {
    fn URLDownloadToFileW(
        p_caller: *mut core::ffi::c_void,
        sz_url: *const u16,
        sz_file_name: *const u16,
        dw_reserved: u32,
        lpfn_cb: *mut core::ffi::c_void,
    ) -> i32;
}

fn is_valid_bdic(path: &Path) -> bool {
    let Ok(meta) = fs::metadata(path) else {
        return false;
    };
    if meta.len() < 100_000 {
        return false;
    }
    let Ok(mut file) = fs::File::open(path) else {
        return false;
    };
    let mut magic = [0u8; 4];
    file.read_exact(&mut magic).is_ok() && &magic == b"BDic"
}

fn download_file(url: &str, dest: &Path) -> bool {
    let url_w: Vec<u16> = OsStr::new(url)
        .encode_wide()
        .chain(std::iter::once(0))
        .collect();
    let dest_w: Vec<u16> = dest
        .as_os_str()
        .encode_wide()
        .chain(std::iter::once(0))
        .collect();
    unsafe {
        URLDownloadToFileW(
            core::ptr::null_mut(),
            url_w.as_ptr(),
            dest_w.as_ptr(),
            0,
            core::ptr::null_mut(),
        ) == 0
    }
}

/// Ensures Chromium's compiled Slovenian Hunspell dictionary (`sl-SI-3-0.bdic`)
/// exists under `EBWebView\Dictionaries` (and hard-linked/copied in `EBWebView`).
fn ensure_slovenian_dictionary(ui_data_dir: &Path) {
    let eb_dir = ui_data_dir.join("EBWebView");
    let dict_dir = eb_dir.join("Dictionaries");
    let primary = dict_dir.join(SL_BDIC_NAME);
    let fallback = eb_dir.join(SL_BDIC_NAME);

    if !is_valid_bdic(&primary) {
        if fs::create_dir_all(&dict_dir).is_err() {
            return;
        }
        let tmp = dict_dir.join("sl-SI-3-0.bdic.tmp");
        let _ = fs::remove_file(&tmp);
        if download_file(SL_BDIC_URL, &tmp) && is_valid_bdic(&tmp) {
            let _ = fs::remove_file(&primary);
            let _ = fs::rename(&tmp, &primary);
        } else {
            let _ = fs::remove_file(&tmp);
        }
    }

    if is_valid_bdic(&primary) && !is_valid_bdic(&fallback) {
        if fs::hard_link(&primary, &fallback).is_err() {
            let _ = fs::copy(&primary, &fallback);
        }
    }
}

/// Creates a WebView2 environment configured with `sl-SI` so Chromium does not
/// fall back to the Windows UI language (`en-US`) and overwrite spellcheck prefs.
pub fn create_slovenian_environment(
    ui_data_dir: &Path,
) -> Result<ICoreWebView2Environment, Box<dyn Error>> {
    let _ = unsafe { CoInitializeEx(None, COINIT_APARTMENTTHREADED) };
    let (tx, rx) = mpsc::channel();
    let options = CoreWebView2EnvironmentOptions::default();
    let data_dir = HSTRING::from(ui_data_dir.as_os_str());
    unsafe {
        options.set_additional_browser_arguments(BROWSER_ARGS.to_string());
        options.set_language("sl-SI".to_string());
        CreateCoreWebView2EnvironmentWithOptions(
            PCWSTR::null(),
            &data_dir,
            &ICoreWebView2EnvironmentOptions::from(options),
            &CreateCoreWebView2EnvironmentCompletedHandler::create(Box::new(
                move |error_code, environment| {
                    let result: windows::core::Result<ICoreWebView2Environment> = (|| {
                        error_code?;
                        environment.ok_or_else(|| windows::core::Error::from(E_POINTER))
                    })();
                    tx.send(result)
                        .map_err(|_| windows::core::Error::from(E_UNEXPECTED))
                },
            )),
        )?;
    }
    Ok(webview2_com::wait_with_pump(rx)??)
}

/// Configures Chromium/WebView2 preferences so Slovenian (`sl`) Hunspell
/// spellchecking is active alongside `en-US`, best-effort without failing launch.
pub fn configure_slovenian_spellcheck(ui_data_dir: &Path) {
    ensure_slovenian_dictionary(ui_data_dir);

    let prefs_path = ui_data_dir
        .join("EBWebView")
        .join("Default")
        .join("Preferences");

    if let Some(parent) = prefs_path.parent() {
        if fs::create_dir_all(parent).is_err() {
            return;
        }
    }

    let existing_raw = fs::read_to_string(&prefs_path).ok();
    let mut root = existing_raw
        .as_deref()
        .and_then(|s| serde_json::from_str::<Value>(s).ok())
        .filter(|v| v.is_object())
        .unwrap_or_else(|| json!({}));

    let before = root.clone();

    if !root["spellcheck"].is_object() {
        root["spellcheck"] = json!({});
    }
    if let Some(sc) = root["spellcheck"].as_object_mut() {
        let mut langs: Vec<String> = vec!["sl".to_string()];
        if let Some(arr) = sc.get("dictionaries").and_then(|v| v.as_array()) {
            for item in arr {
                if let Some(s) = item.as_str() {
                    let trimmed = s.trim();
                    if !trimmed.is_empty()
                        && trimmed != "sl"
                        && !langs.iter().any(|x| x == trimmed)
                    {
                        langs.push(trimmed.to_string());
                    }
                }
            }
        } else {
            langs.push("en-US".to_string());
        }
        sc.insert(
            "dictionaries".to_string(),
            Value::Array(langs.into_iter().map(Value::String).collect()),
        );
        sc.insert("dictionary".to_string(), Value::String(String::new()));
        sc.insert("use_spelling_service".to_string(), Value::Bool(false));
    }

    if !root["intl"].is_object() {
        root["intl"] = json!({});
    }
    if let Some(intl) = root["intl"].as_object_mut() {
        let current = intl
            .get("selected_languages")
            .and_then(|v| v.as_str())
            .unwrap_or("")
            .trim();
        let mut parts: Vec<String> = vec!["sl".to_string()];
        if current.is_empty() {
            parts.push("en-US".to_string());
            parts.push("en".to_string());
        } else {
            for part in current.split(',') {
                let p = part.trim();
                if !p.is_empty() && p != "sl" && !parts.iter().any(|x| x == p) {
                    parts.push(p.to_string());
                }
            }
        }
        intl.insert(
            "selected_languages".to_string(),
            Value::String(parts.join(",")),
        );
    }

    if existing_raw.is_some() && root == before {
        return;
    }

    if let Ok(serialized) = serde_json::to_string(&root) {
        let _ = fs::write(&prefs_path, serialized);
    }
}

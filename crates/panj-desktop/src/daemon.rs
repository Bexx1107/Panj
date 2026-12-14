use std::net::{SocketAddr, TcpStream};
use std::path::{Path, PathBuf};
use std::process::{Child, Command, Stdio};
use std::time::Duration;

#[cfg(windows)]
use std::os::windows::process::CommandExt;

pub const PANJ_PORT: u16 = 9758;
pub const PANJ_ADDR: &str = "127.0.0.1:9758";

const DAEMON_BIN_NAME: &str = if cfg!(windows) { "panjd.exe" } else { "panjd" };

pub fn is_server_online(addr: &str) -> bool {
    if let Ok(socket) = addr.parse::<SocketAddr>() {
        TcpStream::connect_timeout(&socket, Duration::from_millis(50)).is_ok()
    } else {
        false
    }
}

pub fn resolve_daemon_command() -> (String, Vec<String>) {
    let mut args = vec![
        "--port".to_string(),
        PANJ_PORT.to_string(),
        "--host".to_string(),
        "127.0.0.1".to_string(),
    ];
    if let Ok(exe) = std::env::current_exe() {
        args.push("--parent-exe".to_string());
        args.push(exe.to_string_lossy().to_string());

        let mut curr = exe.parent();
        while let Some(dir) = curr {
            let direct = dir.join(DAEMON_BIN_NAME);
            if direct.is_file() {
                return (direct.to_string_lossy().to_string(), args);
            }
            let daemon_sub = dir.join("daemon").join(DAEMON_BIN_NAME);
            if daemon_sub.is_file() {
                return (daemon_sub.to_string_lossy().to_string(), args);
            }
            curr = dir.parent();
        }
    }

    if let Ok(cwd) = std::env::current_dir() {
        let direct = cwd.join(DAEMON_BIN_NAME);
        if direct.is_file() {
            return (direct.to_string_lossy().to_string(), args);
        }
        let daemon_sub = cwd.join("daemon").join(DAEMON_BIN_NAME);
        if daemon_sub.is_file() {
            return (daemon_sub.to_string_lossy().to_string(), args);
        }
    }

    (DAEMON_BIN_NAME.to_string(), args)
}

pub fn find_ui_root(binary_path: &Path) -> PathBuf {
    let has_ui = |dir: &Path| dir.join("ui").join("app").join("index.html").is_file();

    if let Ok(exe) = std::env::current_exe() {
        let mut curr = exe.parent();
        while let Some(dir) = curr {
            if has_ui(dir) {
                return dir.to_path_buf();
            }
            curr = dir.parent();
        }
    }

    let abs_bin = if binary_path.is_absolute() {
        binary_path.to_path_buf()
    } else if let Ok(cwd) = std::env::current_dir() {
        cwd.join(binary_path)
    } else {
        binary_path.to_path_buf()
    };

    let mut curr = abs_bin.parent();
    while let Some(dir) = curr {
        if has_ui(dir) {
            return dir.to_path_buf();
        }
        curr = dir.parent();
    }

    abs_bin
        .parent()
        .map(|p| p.to_path_buf())
        .unwrap_or_else(|| PathBuf::from("."))
}

pub fn try_spawn_server() -> Option<Child> {
    let (binary, args) = resolve_daemon_command();
    let work_dir = find_ui_root(Path::new(&binary));

    let mut cmd = Command::new(&binary);
    cmd.args(&args);
    cmd.current_dir(work_dir);
    cmd.stdin(Stdio::null())
        .stdout(Stdio::null())
        .stderr(Stdio::null());

    #[cfg(windows)]
    {
        const CREATE_NO_WINDOW: u32 = 0x0800_0000;
        cmd.creation_flags(CREATE_NO_WINDOW);
    }

    cmd.spawn().ok()
}

#[cfg(windows)]
pub fn show_windows_error_box(title: &str, message: &str) {
    use std::ffi::OsStr;
    use std::os::windows::ffi::OsStrExt;
    unsafe extern "system" {
        fn MessageBoxW(
            hwnd: *mut core::ffi::c_void,
            text: *const u16,
            caption: *const u16,
            u_type: u32,
        ) -> i32;
    }
    let to_wide = |s: &str| -> Vec<u16> {
        OsStr::new(s).encode_wide().chain(std::iter::once(0)).collect()
    };
    let text_w = to_wide(message);
    let title_w = to_wide(title);
    unsafe {
        let _ = MessageBoxW(
            core::ptr::null_mut(),
            text_w.as_ptr(),
            title_w.as_ptr(),
            0x0000_0010,
        );
    }
}

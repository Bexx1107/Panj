#![windows_subsystem = "windows"]

mod daemon;
#[cfg(windows)]
mod spellcheck;

use serde::Deserialize;
use std::error::Error;
use std::path::PathBuf;
use std::process::Child;
use std::time::{Duration, Instant};
use tao::{
    dpi::LogicalSize,
    event::{Event, WindowEvent},
    event_loop::{ControlFlow, EventLoopBuilder},
    window::{Icon, WindowBuilder},
};
use wry::{WebContext, WebViewBuilder};

#[cfg(windows)]
use tao::platform::windows::WindowBuilderExtWindows;
#[cfg(windows)]
use wry::WebViewBuilderExtWindows;

#[cfg(windows)]
use daemon::show_windows_error_box;
use daemon::{PANJ_ADDR, is_server_online, try_spawn_server};

const ICON_RGBA_32: &[u8] = include_bytes!("../../../assets/panj_icon_32.rgba");

#[derive(Debug)]
enum UserEvent {
    WindowAction(String),
}

#[derive(Deserialize)]
struct UiIpcMessage {
    #[serde(rename = "type")]
    msg_type: String,
}

fn main() {
    if let Err(err) = run() {
        eprintln!("Panj napaka ob zagonu: {err}");
        #[cfg(windows)]
        {
            let msg = format!(
                "Panj se ni mogel zagnati:\n\n{err}\n\nPreveri, da je nameščen Microsoft Edge WebView2 Runtime in da je WebView2Loader.dll poleg Panj.exe."
            );
            show_windows_error_box("Panj — Napaka", &msg);
        }
    }
}

fn run() -> Result<(), Box<dyn Error>> {
    let event_loop = EventLoopBuilder::<UserEvent>::with_user_event().build();
    let proxy = event_loop.create_proxy();

    let window_icon = Icon::from_rgba(ICON_RGBA_32.to_vec(), 32, 32).ok();
    let mut wb = WindowBuilder::new()
        .with_title("Panj")
        .with_decorations(false)
        .with_inner_size(LogicalSize::new(1360.0, 860.0))
        .with_min_inner_size(LogicalSize::new(680.0, 480.0));
    #[cfg(windows)]
    {
        wb = wb.with_undecorated_shadow(true);
    }
    if let Some(icon) = window_icon {
        wb = wb.with_window_icon(Some(icon));
    }
    let window = wb.build(&event_loop)?;

    const CONNECT_HTML: &str = r#"<!DOCTYPE html>
<html lang="sl">
<head>
  <meta charset="UTF-8">
  <title>Panj — Zagon strežnika</title>
  <style>
    body { margin:0; height:100vh; display:flex; align-items:center; justify-content:center;
      background:#eceae4; color:#18191e; font-family:'Segoe UI',sans-serif; }
    .card { max-width:420px; padding:28px; border-radius:8px; background:#f5f3ee;
      border:1px solid rgba(24,25,30,0.12); text-align:center; }
    h1 { margin:0 0 8px; font-size:17px; font-weight:600; }
    p { margin:0 0 16px; font-size:13px; color:#5a5d66; line-height:1.5; }
    button { border:0; border-radius:6px; padding:9px 18px; background:#d99a1e; color:#1a1203;
      font-size:13px; font-weight:600; cursor:pointer; }
  </style>
</head>
<body>
  <div class="card">
    <h1>Zaganjam Panj …</h1>
    <p id="status">Čakam na lokalni strežnik http://127.0.0.1:9758</p>
    <button onclick="check()">Poskusi znova</button>
  </div>
  <script>
    async function check() {
      try {
        const res = await fetch('http://127.0.0.1:9758/api/health', { cache: 'no-store' });
        if (res.ok) { window.location.replace('http://127.0.0.1:9758/app/'); return; }
      } catch (_) {}
      document.getElementById('status').textContent = 'Strežnik še ni dosegljiv na 127.0.0.1:9758. Poskušam znova …';
    }
    setInterval(check, 600);
    check();
  </script>
</body>
</html>"#;

    let mut server_child: Option<Child> = None;
    if !is_server_online(PANJ_ADDR) {
        server_child = try_spawn_server();
        let start = Instant::now();
        while start.elapsed() < Duration::from_millis(8000) {
            if is_server_online(PANJ_ADDR) {
                break;
            }
            std::thread::sleep(Duration::from_millis(50));
        }
    }

    #[cfg(windows)]
    let ui_data_dir: PathBuf = std::env::var("LOCALAPPDATA")
        .map(|p| PathBuf::from(p).join("Panj").join("webview"))
        .unwrap_or_else(|_| PathBuf::from("webview_data"));
    #[cfg(windows)]
    let _ = std::fs::create_dir_all(&ui_data_dir);
    #[cfg(windows)]
    spellcheck::configure_slovenian_spellcheck(&ui_data_dir);
    #[cfg(windows)]
    let sl_env = spellcheck::create_slovenian_environment(&ui_data_dir).ok();
    #[cfg(windows)]
    let mut ui_context = WebContext::new(Some(ui_data_dir));
    #[cfg(not(windows))]
    let mut ui_context = WebContext::default();

    let ipc_proxy = proxy.clone();
    #[cfg(windows)]
    let mut builder = WebViewBuilder::new_with_web_context(&mut ui_context)
        .with_clipboard(true)
        .with_ipc_handler(move |req| {
            if let Ok(msg) = serde_json::from_str::<UiIpcMessage>(req.body()) {
                let _ = ipc_proxy.send_event(UserEvent::WindowAction(msg.msg_type));
            }
        });
    #[cfg(not(windows))]
    let builder = WebViewBuilder::new_with_web_context(&mut ui_context)
        .with_clipboard(true)
        .with_ipc_handler(move |req| {
            if let Ok(msg) = serde_json::from_str::<UiIpcMessage>(req.body()) {
                let _ = ipc_proxy.send_event(UserEvent::WindowAction(msg.msg_type));
            }
        });
    #[cfg(windows)]
    {
        builder = builder.with_additional_browser_args(spellcheck::BROWSER_ARGS);
        if let Some(env) = sl_env {
            builder = builder.with_environment(env);
        }
    }

    let ui_webview = if is_server_online(PANJ_ADDR) {
        builder
            .with_url(format!("http://{PANJ_ADDR}/app/"))
            .build(&window)?
    } else {
        builder.with_html(CONNECT_HTML).build(&window)?
    };

    event_loop.run(move |event, _, control_flow| {
        *control_flow = ControlFlow::Wait;
        let _ = (&ui_webview, &ui_context);

        match event {
            Event::UserEvent(UserEvent::WindowAction(action)) => match action.as_str() {
                "window_drag" => {
                    let _ = window.drag_window();
                }
                "window_minimize" => {
                    window.set_minimized(true);
                }
                "window_maximize" => {
                    window.set_maximized(!window.is_maximized());
                }
                "window_close" => {
                    if let Some(mut child) = server_child.take() {
                        let _ = child.kill();
                    }
                    *control_flow = ControlFlow::Exit;
                }
                _ => {}
            },
            Event::WindowEvent {
                event: WindowEvent::CloseRequested,
                ..
            } => {
                if let Some(mut child) = server_child.take() {
                    let _ = child.kill();
                }
                *control_flow = ControlFlow::Exit;
            }
            _ => {}
        }
    });
}

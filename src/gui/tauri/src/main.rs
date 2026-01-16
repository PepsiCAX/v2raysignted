#![cfg_attr(
    all(not(debug_assertions), target_os = "windows"),
    windows_subsystem = "windows"
)]

use std::process::{Command, Stdio};
use std::sync::{Arc, Mutex};
use tauri::{AppHandle, Manager, State};

// Struct to hold the core process handle
struct CoreProcess(Arc<Mutex<Option<std::process::Child>>>);

#[tauri::command]
async fn connect_vpn(server_id: String, state: State<'_, CoreProcess>) -> Result<String, String> {
    // Send connect command to core via HTTP API
    let client = reqwest::Client::new();
    let response = client
        .post("http://127.0.0.1:3001/api/connect")
        .json(&serde_json::json!({ "serverId": server_id }))
        .send()
        .await
        .map_err(|e| format!("Failed to connect to core: {}", e))?;

    if response.status().is_success() {
        Ok("Connected successfully".to_string())
    } else {
        Err(format!("Connection failed: {}", response.status()))
    }
}

#[tauri::command]
async fn disconnect_vpn(state: State<'_, CoreProcess>) -> Result<String, String> {
    // Send disconnect command to core via HTTP API
    let client = reqwest::Client::new();
    let response = client
        .post("http://127.0.0.1:3001/api/disconnect")
        .send()
        .await
        .map_err(|e| format!("Failed to connect to core: {}", e))?;

    if response.status().is_success() {
        Ok("Disconnected successfully".to_string())
    } else {
        Err(format!("Disconnection failed: {}", response.status()))
    }
}

#[tauri::command]
async fn get_connection_status(state: State<'_, CoreProcess>) -> Result<serde_json::Value, String> {
    // Get status from core via HTTP API
    let client = reqwest::Client::new();
    let response = client
        .get("http://127.0.0.1:3001/api/status")
        .send()
        .await
        .map_err(|e| format!("Failed to connect to core: {}", e))?;

    if response.status().is_success() {
        let status: serde_json::Value = response
            .json()
            .await
            .map_err(|e| format!("Failed to parse response: {}", e))?;
        Ok(status)
    } else {
        Err(format!("Failed to get status: {}", response.status()))
    }
}

#[tauri::command]
async fn get_servers(state: State<'_, CoreProcess>) -> Result<serde_json::Value, String> {
    // Get servers from core via HTTP API
    let client = reqwest::Client::new();
    let response = client
        .get("http://127.0.0.1:3001/api/servers")
        .send()
        .await
        .map_err(|e| format!("Failed to connect to core: {}", e))?;

    if response.status().is_success() {
        let servers: serde_json::Value = response
            .json()
            .await
            .map_err(|e| format!("Failed to parse response: {}", e))?;
        Ok(servers)
    } else {
        Err(format!("Failed to get servers: {}", response.status()))
    }
}

#[tauri::command]
async fn get_current_server(state: State<'_, CoreProcess>) -> Result<serde_json::Value, String> {
    // For now, return a mock server
    // In a real implementation, this would come from the core
    let server = serde_json::json!({
        "id": "server1",
        "name": "US West",
        "location": "Los Angeles, CA",
        "protocol": "v2ray",
        "ping": 45,
        "load": 30
    });
    Ok(server)
}

#[tauri::command]
async fn get_stats(state: State<'_, CoreProcess>) -> Result<serde_json::Value, String> {
    // Get stats from core via HTTP API
    let client = reqwest::Client::new();
    let response = client
        .get("http://127.0.0.1:3001/api/stats")
        .send()
        .await
        .map_err(|e| format!("Failed to connect to core: {}", e))?;

    if response.status().is_success() {
        let stats: serde_json::Value = response
            .json()
            .await
            .map_err(|e| format!("Failed to parse response: {}", e))?;
        Ok(stats)
    } else {
        Err(format!("Failed to get stats: {}", response.status()))
    }
}

#[tauri::command]
async fn get_config(state: State<'_, CoreProcess>) -> Result<serde_json::Value, String> {
    // Get config from core via HTTP API
    let client = reqwest::Client::new();
    let response = client
        .get("http://127.0.0.1:3001/api/config")
        .send()
        .await
        .map_err(|e| format!("Failed to connect to core: {}", e))?;

    if response.status().is_success() {
        let config: serde_json::Value = response
            .json()
            .await
            .map_err(|e| format!("Failed to parse response: {}", e))?;
        Ok(config)
    } else {
        Err(format!("Failed to get config: {}", response.status()))
    }
}

#[tauri::command]
async fn save_config(config: serde_json::Value, state: State<'_, CoreProcess>) -> Result<String, String> {
    // Save config via core HTTP API
    let client = reqwest::Client::new();
    let response = client
        .post("http://127.0.0.1:3001/api/config")
        .json(&config)
        .send()
        .await
        .map_err(|e| format!("Failed to connect to core: {}", e))?;

    if response.status().is_success() {
        Ok("Config saved successfully".to_string())
    } else {
        Err(format!("Failed to save config: {}", response.status()))
    }
}

fn start_core_process(app: &AppHandle) -> Result<(), Box<dyn std::error::Error>> {
    // Start the Go core process
    let core_path = app
        .path_resolver()
        .resolve_resource("bin/v2raysignted-core")
        .expect("failed to resolve core binary");

    let mut child = Command::new(core_path)
        .stdout(Stdio::piped())
        .stderr(Stdio::piped())
        .spawn()
        .expect("failed to start core process");

    // Store the process handle
    let state: State<CoreProcess> = app.state();
    *state.0.lock().unwrap() = Some(child);

    println!("Core process started");
    Ok(())
}

fn stop_core_process(state: State<CoreProcess>) {
    if let Some(mut child) = state.0.lock().unwrap().take() {
        let _ = child.kill();
        let _ = child.wait();
        println!("Core process stopped");
    }
}

fn main() {
    tauri::Builder::default()
        .manage(CoreProcess(Arc::new(Mutex::new(None))))
        .setup(|app| {
            // Start the core process when the app starts
            if let Err(e) = start_core_process(app.handle()) {
                eprintln!("Failed to start core process: {}", e);
            }

            Ok(())
        })
        .invoke_handler(tauri::generate_handler![
            connect_vpn,
            disconnect_vpn,
            get_connection_status,
            get_servers,
            get_current_server,
            get_stats,
            get_config,
            save_config
        ])
        .on_window_event(|event| match event.event() {
            tauri::WindowEvent::CloseRequested { .. } => {
                // Stop the core process when the window is closed
                let state: State<CoreProcess> = event.window().state();
                stop_core_process(state);
            }
            _ => {}
        })
        .run(tauri::generate_context!())
        .expect("error while running tauri application");
}
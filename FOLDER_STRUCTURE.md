# V2raySignted Folder Structure

```
V2raySignted/
├── .github/
│   ├── ISSUE_TEMPLATE/
│   ├── PULL_REQUEST_TEMPLATE.md
│   └── workflows/
│       ├── build.yml
│       ├── test.yml
│       └── release.yml
├── docs/
│   ├── architecture.md
│   ├── build_instructions.md
│   ├── security_model.md
│   ├── ui_ux_principles.md
│   └── roadmap.md
├── src/
│   ├── core/
│   │   ├── engines/
│   │   │   ├── v2ray/
│   │   │   │   ├── config.go
│   │   │   │   ├── connection.go
│   │   │   │   └── ...
│   │   │   ├── xray/
│   │   │   │   ├── config.go
│   │   │   │   └── ...
│   │   │   ├── trojan/
│   │   │   │   ├── config.go
│   │   │   │   └── ...
│   │   │   ├── shadowsocks/
│   │   │   │   ├── config.go
│   │   │   │   └── ...
│   │   │   ├── wireguard/
│   │   │   │   ├── config.go
│   │   │   │   └── ...
│   │   │   └── fallback/
│   │   │       ├── config.go
│   │   │       └── ...
│   │   ├── abstraction/
│   │   │   ├── engine.go
│   │   │   ├── factory.go
│   │   │   └── ...
│   │   ├── config/
│   │   │   ├── manager.go
│   │   │   ├── encryption.go
│   │   │   └── ...
│   │   ├── network/
│   │   │   ├── dns.go
│   │   │   ├── security.go
│   │   │   └── ...
│   │   └── api/
│   │       ├── ipc.go
│   │       ├── handler.go
│   │       └── ...
│   ├── gui/
│   │   ├── tauri/
│   │   │   ├── src/
│   │   │   │   ├── main.rs
│   │   │   │   ├── components/
│   │   │   │   │   ├── connection/
│   │   │   │   │   │   ├── ConnectionManager.vue
│   │   │   │   │   │   ├── ServerSelector.vue
│   │   │   │   │   │   └── ...
│   │   │   │   │   ├── settings/
│   │   │   │   │   │   ├── SettingsPanel.vue
│   │   │   │   │   │   └── ...
│   │   │   │   │   ├── dashboard/
│   │   │   │   │   │   ├── Dashboard.vue
│   │   │   │   │   │   ├── SpeedGraph.vue
│   │   │   │   │   │   └── ...
│   │   │   │   │   └── ...
│   │   │   │   ├── App.vue
│   │   │   │   ├── main.js
│   │   │   │   └── ...
│   │   │   ├── tauri.conf.json
│   │   │   └── ...
│   │   └── electron/
│   │       ├── src/
│   │       │   ├── main.js
│   │       │   ├── renderer/
│   │       │   │   ├── components/
│   │       │   │   │   ├── ConnectionManager.jsx
│   │       │   │   │   ├── ServerSelector.jsx
│   │       │   │   │   └── ...
│   │       │   │   ├── App.jsx
│   │       │   │   └── ...
│   │       │   └── ...
│   │       └── ...
│   ├── plugins/
│   │   ├── js/
│   │   │   ├── example.js
│   │   │   └── ...
│   │   ├── wasm/
│   │   │   ├── example.wasm
│   │   │   └── ...
│   │   └── hooks/
│   │       ├── automation.js
│   │       └── ...
│   └── assets/
│       ├── themes/
│       │   ├── dark.json
│       │   ├── light.json
│       │   └── ...
│       ├── icons/
│       │   ├── app-icon.png
│       │   └── ...
│       └── ...
├── build/
│   ├── windows/
│   │   ├── build.ps1
│   │   └── ...
│   ├── macos/
│   │   ├── build.sh
│   │   └── ...
│   ├── linux/
│   │   ├── build.sh
│   │   └── ...
│   └── ...
├── tests/
│   ├── unit/
│   │   ├── core/
│   │   │   ├── engines/
│   │   │   │   ├── v2ray_test.go
│   │   │   │   └── ...
│   │   │   └── ...
│   │   └── gui/
│   │       ├── components/
│   │       │   ├── ConnectionManager_test.js
│   │       │   └── ...
│   │       └── ...
│   └── integration/
│       ├── core_test.go
│       └── ...
├── scripts/
│   ├── setup_dev_env.sh
│   ├── update_deps.sh
│   └── ...
├── .gitignore
├── LICENSE
├── README.md
├── go.mod
├── go.sum
├── package.json
├── tauri.conf.json
└── ...
```

## Key Directories

1. **core/**: Contains the backend logic for VPN engines, configuration management, and network security.
2. **gui/**: Houses the frontend code for Tauri + Vue and Electron + React implementations.
3. **plugins/**: Stores JS and WASM plugins, as well as automation hooks.
4. **assets/**: Contains themes, icons, and other static assets.
5. **build/**: Includes platform-specific build scripts.
6. **tests/**: Contains unit and integration tests.
7. **scripts/**: Utility scripts for development and deployment.

## File Naming Conventions

- **Go Files**: Use snake_case (e.g., `config_manager.go`).
- **JavaScript/TypeScript Files**: Use camelCase (e.g., `connectionManager.js`).
- **Vue/React Components**: Use PascalCase (e.g., `ConnectionManager.vue`).
- **Test Files**: Append `_test` to the filename (e.g., `config_manager_test.go`).

## Build Output

- **Windows**: Outputs to `build/windows/`.
- **macOS**: Outputs to `build/macos/`.
- **Linux**: Outputs to `build/linux/`.

## Modularity

- Each VPN engine is isolated in its own directory for easy maintenance and updates.
- GUI components are modular and reusable across different platforms.
- Plugins are self-contained and can be added or removed without affecting the core.

# V2raySignted Build Instructions

## Prerequisites

### System Requirements
- **Windows**: Windows 10 or later, Visual Studio 2022 with C++ build tools
- **macOS**: macOS 10.15 or later, Xcode 12 or later
- **Linux**: Ubuntu 18.04 or later, GCC 7 or later

### Development Tools
- **Go**: Version 1.19 or later
- **Node.js**: Version 16 or later
- **Rust**: Version 1.60 or later (for Tauri)
- **Tauri CLI**: `npm install -g @tauri-apps/cli`
- **Git**: For cloning repositories

### Dependencies
- **V2Ray Core**: Download from https://github.com/v2fly/v2ray-core
- **Xray Core**: Download from https://github.com/XTLS/Xray-core
- **WireGuard**: Download from https://www.wireguard.com/install/

## Project Setup

1. **Clone the Repository**
   ```bash
   git clone https://github.com/your-org/v2raysignted.git
   cd v2raysignted
   ```

2. **Install Go Dependencies**
   ```bash
   go mod download
   ```

3. **Install Node.js Dependencies**
   ```bash
   npm install
   ```

4. **Install Tauri Dependencies**
   ```bash
   npm run tauri dev -- --help  # This will install Tauri dependencies
   ```

## Building the Core (Go)

### Windows
```bash
cd src/core
go build -o ../../build/windows/v2raysignted-core.exe -ldflags="-s -w"
```

### macOS
```bash
cd src/core
GOOS=darwin GOARCH=amd64 go build -o ../../build/macos/v2raysignted-core -ldflags="-s -w"
```

### Linux
```bash
cd src/core
GOOS=linux GOARCH=amd64 go build -o ../../build/linux/v2raysignted-core -ldflags="-s -w"
```

## Building the GUI (Tauri + Vue)

### Development Build
```bash
npm run tauri dev
```

### Production Build

#### Windows
```bash
npm run tauri build -- --target x86_64-pc-windows-msvc
```

#### macOS
```bash
npm run tauri build -- --target x86_64-apple-darwin
```

#### Linux
```bash
npm run tauri build -- --target x86_64-unknown-linux-gnu
```

## Cross-Platform Builds

### Using GitHub Actions
The project includes GitHub Actions workflows for automated builds:

- `.github/workflows/build.yml`: Main build workflow
- `.github/workflows/test.yml`: Testing workflow
- `.github/workflows/release.yml`: Release workflow

To trigger a build:
1. Push to the main branch
2. Create a release tag (e.g., `v1.0.0`)

### Manual Cross-Compilation

#### Building for Windows on Linux/macOS
```bash
# Install cross-compilation tools
sudo apt-get install gcc-mingw-w64  # On Ubuntu
brew install mingw-w64              # On macOS

# Build Go core
GOOS=windows GOARCH=amd64 CGO_ENABLED=1 CC=x86_64-w64-mingw32-gcc go build -o build/windows/v2raysignted-core.exe

# Build Tauri app
npm run tauri build -- --target x86_64-pc-windows-msvc
```

#### Building for macOS on Linux
```bash
# Install osxcross
git clone https://github.com/tpoechtrager/osxcross
cd osxcross
wget https://s3.dockerproject.org/darwin/v2/MacOSX10.10.sdk.tar.xz
mv MacOSX10.10.sdk.tar.xz tarballs/
./build.sh

# Build Go core
GOOS=darwin GOARCH=amd64 CGO_ENABLED=1 CC=o64-clang go build -o build/macos/v2raysignted-core

# Build Tauri app (requires macOS host for signing)
```

## VPN Engine Integration

### V2Ray/Xray Setup
1. Download the appropriate binaries for your platform
2. Place them in `src/core/engines/v2ray/bin/` and `src/core/engines/xray/bin/`
3. Update the engine configuration files accordingly

### WireGuard Setup
1. Install WireGuard tools for your platform
2. Ensure the `wg` command is available in PATH
3. Configure permissions for network interface management

### Trojan/Shadowsocks Setup
1. These engines are typically built into the core
2. Ensure all required Go modules are installed
3. Test connectivity during development

## Packaging and Distribution

### Windows
- Use NSIS or WiX for installer creation
- Include all required DLLs and runtime dependencies
- Sign the executable with a code signing certificate

### macOS
- Create a .dmg file using `hdiutil`
- Sign the application with a Developer ID certificate
- Notarize the application with Apple

### Linux
- Create .deb packages using `dpkg-deb`
- Create .rpm packages using `rpmbuild`
- Provide AppImage for universal distribution

## Testing

### Unit Tests
```bash
# Go tests
go test ./src/core/...

# JavaScript tests
npm test
```

### Integration Tests
```bash
# Run integration tests
npm run test:integration
```

### Manual Testing
1. Test VPN connections on all supported protocols
2. Verify GUI functionality across different screen sizes
3. Test system tray and hotkey functionality
4. Validate security features (encryption, leak protection)

## Deployment

### Automated Deployment
- Use GitHub Actions for CI/CD
- Deploy to GitHub Releases for public distribution
- Use separate repositories for different platforms if needed

### Manual Deployment
1. Build all targets
2. Create installers/packages
3. Sign binaries where required
4. Upload to distribution channels
5. Update documentation and changelogs

## Troubleshooting

### Common Build Issues

#### Go Build Errors
- Ensure all dependencies are installed: `go mod tidy`
- Check Go version compatibility
- Verify CGO requirements for cross-compilation

#### Tauri Build Errors
- Ensure Rust toolchain is installed: `rustup update`
- Check Node.js version compatibility
- Verify system dependencies (e.g., webkit2gtk on Linux)

#### VPN Engine Issues
- Ensure engine binaries are executable
- Check file permissions
- Verify network access for downloads

### Performance Optimization
- Use `go build -ldflags="-s -w"` to strip debug information
- Enable compiler optimizations in Rust
- Minimize bundle size in Tauri builds

### Security Considerations
- Sign all binaries before distribution
- Use reproducible builds where possible
- Implement supply chain security measures

## Continuous Integration

### GitHub Actions Setup
```yaml
# .github/workflows/build.yml
name: Build
on:
  push:
    branches: [ main ]
  pull_request:
    branches: [ main ]

jobs:
  build:
    runs-on: ${{ matrix.os }}
    strategy:
      matrix:
        os: [ubuntu-latest, windows-latest, macos-latest]
    steps:
    - uses: actions/checkout@v2
    - name: Setup Go
      uses: actions/setup-go@v2
      with:
        go-version: 1.19
    - name: Setup Node.js
      uses: actions/setup-node@v2
      with:
        node-version: 16
    - name: Install dependencies
      run: npm install
    - name: Build core
      run: go build ./src/core
    - name: Build GUI
      run: npm run tauri build
```

This setup ensures consistent builds across all platforms and catches issues early in development.

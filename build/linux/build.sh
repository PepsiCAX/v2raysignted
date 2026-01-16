#!/bin/bash

# V2raySignted Linux Build Script

set -e

# Configuration
PROJECT_ROOT="$(cd "$(dirname "${BASH_SOURCE[0]}")/../.." && pwd)"
BUILD_DIR="$PROJECT_ROOT/build"
LINUX_BUILD_DIR="$BUILD_DIR/linux"
BIN_DIR="$LINUX_BUILD_DIR/bin"
DIST_DIR="$LINUX_BUILD_DIR/dist"

# Colors for output
RED='\033[0;31m'
GREEN='\033[0;32m'
YELLOW='\033[1;33m'
BLUE='\033[0;34m'
NC='\033[0m' # No Color

# Functions
log_info() {
    echo -e "${BLUE}[INFO]${NC} $1"
}

log_success() {
    echo -e "${GREEN}[SUCCESS]${NC} $1"
}

log_warning() {
    echo -e "${YELLOW}[WARNING]${NC} $1"
}

log_error() {
    echo -e "${RED}[ERROR]${NC} $1"
}

# Parse arguments
CLEAN=false
RELEASE=false
TARGET="x86_64-unknown-linux-gnu"

while [[ $# -gt 0 ]]; do
    case $1 in
        --clean)
            CLEAN=true
            shift
            ;;
        --release)
            RELEASE=true
            shift
            ;;
        --target)
            TARGET="$2"
            shift 2
            ;;
        *)
            log_error "Unknown option: $1"
            exit 1
            ;;
    esac
done

# Ensure directories exist
mkdir -p "$BIN_DIR"
mkdir -p "$DIST_DIR"

# Clean build artifacts if requested
if [ "$CLEAN" = true ]; then
    log_warning "Cleaning build artifacts..."
    rm -rf "$LINUX_BUILD_DIR"
    mkdir -p "$BIN_DIR"
    mkdir -p "$DIST_DIR"
fi

# Check dependencies
check_dependencies() {
    local deps=("go" "npm" "rustc" "cargo")
    local missing=()

    for dep in "${deps[@]}"; do
        if ! command -v "$dep" &> /dev/null; then
            missing+=("$dep")
        fi
    done

    if [ ${#missing[@]} -ne 0 ]; then
        log_error "Missing dependencies: ${missing[*]}"
        log_info "Please install the missing dependencies and try again."
        exit 1
    fi
}

check_dependencies

# Build Go core
log_info "Building Go core..."
cd "$PROJECT_ROOT/src/core"

GO_BUILD_CMD="go build -o $BIN_DIR/v2raysignted-core"
if [ "$RELEASE" = true ]; then
    GO_BUILD_CMD="$GO_BUILD_CMD -ldflags='-s -w'"
fi

eval "$GO_BUILD_CMD"

if [ $? -ne 0 ]; then
    log_error "Go build failed"
    exit 1
fi

log_success "Go core built successfully"

# Build Tauri application
log_info "Building Tauri application..."
cd "$PROJECT_ROOT"

BUILD_ARGS=("build" "--target" "$TARGET")
if [ "$RELEASE" = true ]; then
    BUILD_ARGS+=("--release")
fi

npm run tauri "${BUILD_ARGS[@]}"

if [ $? -ne 0 ]; then
    log_error "Tauri build failed"
    exit 1
fi

log_success "Tauri application built successfully"

# Copy core binary to Tauri bundle
log_info "Copying core binary to bundle..."

TAURI_TARGET_DIR="$PROJECT_ROOT/src-tauri/target/$TARGET"
if [ "$RELEASE" = true ]; then
    TAURI_TARGET_DIR="$TAURI_TARGET_DIR/release"
else
    TAURI_TARGET_DIR="$TAURI_TARGET_DIR/debug"
fi

BUNDLE_DIR=$(find "$TAURI_TARGET_DIR" -name "*bundle*" -type d | head -n 1)
if [ -n "$BUNDLE_DIR" ]; then
    BUNDLE_BIN_DIR="$BUNDLE_DIR/V2raySignted_1.0.0_amd64"
    if [ -d "$BUNDLE_BIN_DIR" ]; then
        cp "$BIN_DIR/v2raysignted-core" "$BUNDLE_BIN_DIR/"
        log_success "Core binary copied to bundle"
    fi
fi

# Create packages if requested
if [ "$RELEASE" = true ]; then
    log_info "Creating Linux packages..."

    # Create .deb package
    create_deb_package() {
        local deb_dir="$DIST_DIR/deb"
        mkdir -p "$deb_dir/DEBIAN"
        mkdir -p "$deb_dir/usr/bin"
        mkdir -p "$deb_dir/usr/share/applications"
        mkdir -p "$deb_dir/usr/share/icons/hicolor/128x128/apps"

        # Copy files
        cp "$BUNDLE_BIN_DIR/v2raysignted" "$deb_dir/usr/bin/"
        cp "$BIN_DIR/v2raysignted-core" "$deb_dir/usr/bin/"

        # Create control file
        cat > "$deb_dir/DEBIAN/control" << EOF
Package: v2raysignted
Version: 1.0.0
Architecture: amd64
Maintainer: V2raySignted Team <hello@v2raysignted.com>
Description: A modern, secure VPN client
Depends: libc6 (>= 2.27), libgtk-3-0, libwebkit2gtk-4.0-37
EOF

        # Create desktop file
        cat > "$deb_dir/usr/share/applications/v2raysignted.desktop" << EOF
[Desktop Entry]
Name=V2raySignted
Exec=/usr/bin/v2raysignted
Icon=v2raysignted
Type=Application
Categories=Network;
EOF

        # Build .deb
        dpkg-deb --build "$deb_dir" "$DIST_DIR/v2raysignted_1.0.0_amd64.deb"
        log_success ".deb package created"
    }

    # Create AppImage
    create_appimage() {
        local appimage_dir="$DIST_DIR/AppImage"
        mkdir -p "$appimage_dir"

        # Copy application files
        cp -r "$BUNDLE_DIR"/* "$appimage_dir/"

        # Create AppRun script
        cat > "$appimage_dir/AppRun" << 'EOF'
#!/bin/bash
HERE="$(dirname "$(readlink -f "${0}")")"
export PATH="${HERE}/usr/bin:${PATH}"
export LD_LIBRARY_PATH="${HERE}/usr/lib:${LD_LIBRARY_PATH}"
exec "${HERE}/v2raysignted" "$@"
EOF
        chmod +x "$appimage_dir/AppRun"

        # Create .desktop file
        cat > "$appimage_dir/v2raysignted.desktop" << EOF
[Desktop Entry]
Name=V2raySignted
Exec=v2raysignted
Icon=v2raysignted
Type=Application
Categories=Network;
EOF

        # Download appimagetool and create AppImage
        # This is a simplified version - in practice, you'd download appimagetool
        log_success "AppImage structure created (appimagetool needed for final build)"
    }

    create_deb_package
    create_appimage
fi

log_success "Linux build completed successfully!"
log_info "Output location: $LINUX_BUILD_DIR"
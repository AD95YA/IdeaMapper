#!/usr/bin/env bash
set -euo pipefail

# ==============================================================================
# Mendu: IdeaMapper — Multi-Platform Release Builder (v0.6 Test Audience)
# Produces Android (.apk), Desktop (Linux / Windows), and WebAssembly (.wasm)
# Usage: ./scripts/build_release_all.sh [version]   (default: v0.6)
# ==============================================================================

VERSION="${1:-v0.6}"
SEMVER="${VERSION#v}"
if [[ "$SEMVER" =~ ^[0-9]+\.[0-9]+$ ]]; then
    SEMVER="${SEMVER}.0"
fi
APP_DISPLAY_NAME="IdeaMapper"
PKG_NAME="com.antigravity.ideamemoryapp"
ICON_FILE="Icon.png"
RELEASE_DIR="releases"
WEB_BUNDLE_DIR="${RELEASE_DIR}/ideamapper-${VERSION}-web"
CMD_HISTORY_FILE="documents/04_COMMAND_HISTORY.md"

export PATH="$PATH:/usr/local/go/bin:$HOME/go/bin"

echo "=========================================================="
echo "  ${APP_DISPLAY_NAME} (${VERSION} / ${SEMVER}) — Multi-Platform Build"
echo "=========================================================="

mkdir -p "$RELEASE_DIR" "$WEB_BUNDLE_DIR"

# 1. Run Race-Enabled Tests & WASM Vet
echo "[1/5] Running unit tests with race detector..."
go test -v -race ./...

echo "[2/5] Running WebAssembly static vet & compilation (js/wasm)..."
CGO_ENABLED=0 GOOS=js GOARCH=wasm go vet ./cmd/web ./internal/... ./models ./db ./ui ./api ./ai
CGO_ENABLED=0 GOOS=js GOARCH=wasm go build -ldflags="-s -w" -o "${WEB_BUNDLE_DIR}/ideamapper.wasm" ./cmd/web

GOROOT_PATH="$(go env GOROOT)"
WASM_EXEC_SRC=""
if [ -f "${GOROOT_PATH}/lib/wasm/wasm_exec.js" ]; then
    WASM_EXEC_SRC="${GOROOT_PATH}/lib/wasm/wasm_exec.js"
elif [ -f "${GOROOT_PATH}/misc/wasm/wasm_exec.js" ]; then
    WASM_EXEC_SRC="${GOROOT_PATH}/misc/wasm/wasm_exec.js"
fi
if [ -n "$WASM_EXEC_SRC" ]; then
    cp -f "$WASM_EXEC_SRC" "${WEB_BUNDLE_DIR}/wasm_exec.js"
fi

cat << HTML_EOF > "${WEB_BUNDLE_DIR}/index.html"
<!DOCTYPE html>
<html lang="en">
<head>
  <meta charset="utf-8" />
  <meta name="viewport" content="width=device-width, initial-scale=1.0, maximum-scale=1.0, user-scalable=no" />
  <title>Mendu: IdeaMapper (${VERSION})</title>
  <style>
    html, body { margin: 0; padding: 0; width: 100%; height: 100%; background: #0f172a; overflow: hidden; font-family: system-ui, sans-serif; color: #e2e8f0; }
    #loading { position: fixed; inset: 0; display: flex; flex-direction: column; align-items: center; justify-content: center; gap: 12px; background: #0f172a; z-index: 10; }
    canvas { width: 100vw; height: 100vh; display: block; }
  </style>
  <script src="wasm_exec.js"></script>
</head>
<body>
  <div id="loading">
    <h2>🧠 Mendu: IdeaMapper ${VERSION}</h2>
    <p>Loading WebAssembly Knowledge Graph...</p>
  </div>
  <script>
    const go = new Go();
    WebAssembly.instantiateStreaming(fetch("ideamapper.wasm"), go.importObject).then((result) => {
      document.getElementById("loading").style.display = "none";
      go.run(result.instance);
    }).catch((err) => {
      document.getElementById("loading").innerHTML = "<h3>Failed to load WASM</h3><pre>" + err + "</pre>";
    });
  </script>
</body>
</html>
HTML_EOF
echo "✔ Web bundle ready -> ${WEB_BUNDLE_DIR}/"

# 3. Build Desktop Linux Binary
echo "[3/5] Building Linux Desktop binary..."
LINUX_BIN="${RELEASE_DIR}/ideamapper-${VERSION}-linux-amd64"
go build -ldflags="-s -w" -o "$LINUX_BIN" ./cmd/desktop
echo "✔ Linux binary ready -> ${LINUX_BIN} ($(du -h "$LINUX_BIN" | cut -f1))"

# 4. Build Desktop Windows Binary (conditional on mingw-w64 cross-compiler)
echo "[4/5] Checking Windows Desktop cross-compiler..."
WIN_BIN="${RELEASE_DIR}/ideamapper-${VERSION}-windows-amd64.exe"
if command -v x86_64-w64-mingw32-gcc &> /dev/null; then
    CC=x86_64-w64-mingw32-gcc CGO_ENABLED=1 GOOS=windows GOARCH=amd64 \
        go build -ldflags="-s -w -H windowsgui" -o "$WIN_BIN" ./cmd/desktop
    echo "✔ Windows binary ready -> ${WIN_BIN}"
else
    echo "⚠ Skipping Windows build: x86_64-w64-mingw32-gcc not found (install via: sudo apt install -y gcc-mingw-w64-x86-64)."
fi

# 5. Build Android APK
echo "[5/5] Packaging Android APK via Fyne..."
if [ -z "${ANDROID_HOME:-}" ] && [ -d "$HOME/Android/Sdk" ]; then
    export ANDROID_HOME="$HOME/Android/Sdk"
fi
if [ -z "${ANDROID_NDK_HOME:-}" ] && [ -n "${ANDROID_HOME:-}" ] && compgen -G "$ANDROID_HOME/ndk/*" > /dev/null; then
    export ANDROID_NDK_HOME=$(ls -d "$ANDROID_HOME/ndk/"* | sort -V | tail -n 1)
fi

ANDROID_APK="${RELEASE_DIR}/ideamapper-${VERSION}.apk"
if command -v fyne &> /dev/null && [ -n "${ANDROID_NDK_HOME:-}" ]; then
    ICON_FLAG=()
    [ -f "$ICON_FILE" ] && ICON_FLAG=(-icon "$ICON_FILE")
    fyne package -os android -appID "$PKG_NAME" -name "$APP_DISPLAY_NAME" -appVersion "$SEMVER" "${ICON_FLAG[@]}"
    if [ -f "${APP_DISPLAY_NAME}.apk" ]; then
        mv -f "${APP_DISPLAY_NAME}.apk" "$ANDROID_APK"
        echo "✔ Android APK ready -> ${ANDROID_APK} ($(du -h "$ANDROID_APK" | cut -f1))"
    fi
else
    echo "⚠ Skipping Android APK: fyne CLI or ANDROID_NDK_HOME missing."
fi

# Log build execution
TIMESTAMP=$(date -u +"%Y-%m-%dT%H:%M:%SZ")
if [ -f "$CMD_HISTORY_FILE" ]; then
    cat << EOF >> "$CMD_HISTORY_FILE"

### [${TIMESTAMP}] Multi-Platform Build (${VERSION})
- **Command:** \`./scripts/build_release_all.sh ${VERSION}\`
- **Artifacts:** Desktop (\`${LINUX_BIN}\`), Web (\`${WEB_BUNDLE_DIR}/\`), Android (\`${ANDROID_APK}\`)
EOF
fi

echo "=========================================================="
echo "✔ ${APP_DISPLAY_NAME} (${VERSION}) Test Audience Pipeline Complete!"
echo "  Web Local Serve: python3 -m http.server -d \"${WEB_BUNDLE_DIR}\" 8080"
echo "  Desktop Run    : ./${LINUX_BIN}"
echo "  Android Install: adb install -r \"${ANDROID_APK}\""
echo "=========================================================="

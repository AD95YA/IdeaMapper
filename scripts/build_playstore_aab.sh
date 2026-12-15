#!/usr/bin/env bash
set -euo pipefail

# ==============================================================================
# Mendu: IdeaMapper — Google Play Store Signed Android App Bundle (.aab) Builder
# Target: Play Store Closed Testing / Beta track -> dist/ideamapper-beta.aab
# ==============================================================================

APP_DISPLAY_NAME="IdeaMapper"
APP_SLUG="ideamapper"
PKG_NAME="com.antigravity.ideamemoryapp"
ICON_FILE="Icon.png"
DIST_DIR="dist"
TARGET_AAB="${DIST_DIR}/${APP_SLUG}-beta.aab"
PROPS_FILE="keystore.properties"
CMD_HISTORY_FILE="documents/04_COMMAND_HISTORY.md"
SCRIPT_PATH="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)/$(basename "${BASH_SOURCE[0]}")"

export PATH="$PATH:/usr/local/go/bin:$HOME/go/bin"

bump_semver() {
    local ver="$1"
    if [[ ! "$ver" =~ ^([0-9]+)\.([0-9]+)\.([0-9]+)$ ]]; then
        echo "✖ Error: Invalid APP_VERSION '$ver' (expected MAJOR.MINOR.PATCH, e.g. 0.7.9)." >&2
        return 1
    fi
    local major=$((10#${BASH_REMATCH[1]}))
    local minor=$((10#${BASH_REMATCH[2]}))
    local patch=$((10#${BASH_REMATCH[3]}))

    if [ "$patch" -ge 9 ]; then
        patch=0
        if [ "$minor" -ge 9 ]; then
            minor=0
            major=$((major + 1))
        else
            minor=$((minor + 1))
        fi
    else
        patch=$((patch + 1))
    fi

    printf '%d.%d.%d\n' "$major" "$minor" "$patch"
}

bump_build() {
    local build="$1"
    if [[ ! "$build" =~ ^[0-9]+$ ]]; then
        echo "✖ Error: Invalid APP_BUILD '$build' (expected positive integer)." >&2
        return 1
    fi
    local num=$((10#$build))
    printf '%d\n' $((num + 1))
}

persist_version_state() {
    local script_path="$1"
    local props_path="$2"
    local next_ver="$3"
    local next_build="$4"

    local tmp_script
    tmp_script=$(mktemp "${script_path}.tmp.XXXXXX")
    awk -v ver="$next_ver" -v bld="$next_build" '
        /^APP_VERSION="\$\{APP_VERSION:-[^}]+\}"/ {
            print "APP_VERSION=\"${APP_VERSION:-" ver "}\""
            next
        }
        /^APP_BUILD="\$\{APP_BUILD:-[^}]+\}"/ {
            print "APP_BUILD=\"${APP_BUILD:-" bld "}\""
            next
        }
        { print }
    ' "$script_path" > "$tmp_script"
    if [ -x "$script_path" ]; then
        chmod 755 "$tmp_script"
    else
        chmod 644 "$tmp_script"
    fi
    mv -f "$tmp_script" "$script_path"

    if [ -f "$props_path" ]; then
        local tmp_props
        tmp_props=$(mktemp "${props_path}.tmp.XXXXXX")
        awk -v ver="$next_ver" -v bld="$next_build" '
            /^[[:space:]]*APP_VERSION[[:space:]]*=/ {
                print "APP_VERSION=" ver
                next
            }
            /^[[:space:]]*APP_BUILD[[:space:]]*=/ {
                print "APP_BUILD=" bld
                next
            }
            { print }
        ' "$props_path" > "$tmp_props"
        mv -f "$tmp_props" "$props_path"
    fi
}

# Allow unit tests to source helper functions without executing the full build pipeline.
if [[ "${BASH_SOURCE[0]}" != "${0}" ]]; then
    return 0
fi

echo "=========================================================="
echo "  ${APP_DISPLAY_NAME} — Google Play Store Beta (.aab) Release"
echo "=========================================================="

# ------------------------------------------------------------------------------
# 1. Load Keystore Config (env vars take precedence over keystore.properties)
# ------------------------------------------------------------------------------
if [ -f "$PROPS_FILE" ]; then
    echo "ℹ Loading signing properties from ${PROPS_FILE}..."
    while IFS='=' read -r raw_key raw_val; do
        key=$(echo "$raw_key" | xargs)
        [[ -z "$key" || "$key" =~ ^# ]] && continue
        val="${raw_val%$'\r'}"
        val=$(echo "$val" | sed -e 's/^[[:space:]]*//' -e 's/[[:space:]]*$//')
        case "$key" in
            STORE_FILE)     STORE_FILE="${STORE_FILE:-$val}" ;;
            STORE_PASSWORD) STORE_PASSWORD="${STORE_PASSWORD:-$val}" ;;
            KEY_ALIAS)      KEY_ALIAS="${KEY_ALIAS:-$val}" ;;
            KEY_PASSWORD)   KEY_PASSWORD="${KEY_PASSWORD:-$val}" ;;
            APP_VERSION)     APP_VERSION="${APP_VERSION:-$val}" ;;
            APP_BUILD)       APP_BUILD="${APP_BUILD:-$val}" ;;
            MIN_SDK_VERSION) MIN_SDK_VERSION="${MIN_SDK_VERSION:-$val}" ;;
        esac
    done < "$PROPS_FILE"
fi

STORE_FILE="${STORE_FILE:-keystore/upload-keystore.jks}"
KEY_ALIAS="${KEY_ALIAS:-upload}"
APP_VERSION="${APP_VERSION:-0.6.1}"
APP_BUILD="${APP_BUILD:-7}"
MIN_SDK_VERSION="${MIN_SDK_VERSION:-24}"

PREV_APP_VERSION="$APP_VERSION"
PREV_APP_BUILD="$APP_BUILD"
APP_VERSION="$(bump_semver "$PREV_APP_VERSION")"
APP_BUILD="$(bump_build "$PREV_APP_BUILD")"

echo "ℹ Auto-incrementing Play Store release version for this build:"
echo "  • APP_VERSION : ${PREV_APP_VERSION} -> ${APP_VERSION}"
echo "  • APP_BUILD   : ${PREV_APP_BUILD} -> ${APP_BUILD}"

if [ ! -f "$STORE_FILE" ]; then
    echo "✖ Error: Keystore file '${STORE_FILE}' not found."
    echo "  Create it via keytool or set STORE_FILE in keystore.properties / environment."
    exit 1
fi

if [ -z "${STORE_PASSWORD:-}" ]; then
    if [ -t 0 ]; then
        read -r -s -p "Enter Keystore password for ${STORE_FILE}: " STORE_PASSWORD
        echo ""
    else
        echo "✖ Error: STORE_PASSWORD is required (set in gitignored ${PROPS_FILE} or env var)."
        exit 1
    fi
fi

if [ -z "${KEY_PASSWORD:-}" ]; then
    KEY_PASSWORD="$STORE_PASSWORD"
fi

# ------------------------------------------------------------------------------
# 2. Auto-Detect Java JDK (javac/jarsigner), Android SDK & NDK (WSL2 + Linux)
# ------------------------------------------------------------------------------
if ! command -v javac &> /dev/null || ! command -v jarsigner &> /dev/null; then
    for candidate in \
        "${JAVA_HOME:-}/bin" \
        /usr/lib/jvm/java-17-openjdk-amd64/bin \
        /usr/lib/jvm/java-21-openjdk-amd64/bin \
        /usr/lib/jvm/default-java/bin \
        "$HOME/.sdkman/candidates/java/current/bin"; do
        if [ -x "${candidate}/javac" ] && [ -x "${candidate}/jarsigner" ]; then
            export JAVA_HOME="$(dirname "$candidate")"
            export PATH="${candidate}:$PATH"
            break
        fi
    done
fi

if ! command -v javac &> /dev/null || ! command -v jarsigner &> /dev/null; then
    echo "✖ Error: 'javac' and 'jarsigner' (JDK) are required in \$PATH."
    exit 1
fi
echo "✔ Found Java JDK    : $(javac -version 2>&1) ($(command -v jarsigner))"

if [ -z "${ANDROID_HOME:-}" ]; then
    for sdk_dir in "$HOME/Android/Sdk" "$HOME/Android/sdk"; do
        if [ -d "$sdk_dir" ]; then
            export ANDROID_HOME="$sdk_dir"
            break
        fi
    done
fi
if [ -n "${ANDROID_HOME:-}" ]; then
    echo "✔ Found Android SDK : ${ANDROID_HOME}"
    export PATH="$PATH:${ANDROID_HOME}/cmdline-tools/latest/bin:${ANDROID_HOME}/platform-tools"
else
    echo "✖ Error: ANDROID_HOME not found."
    exit 1
fi

if [ -z "${ANDROID_NDK_HOME:-}" ]; then
    if [ -d "${ANDROID_HOME}/ndk-bundle" ]; then
        export ANDROID_NDK_HOME="${ANDROID_HOME}/ndk-bundle"
    elif compgen -G "${ANDROID_HOME}/ndk/*" > /dev/null; then
        export ANDROID_NDK_HOME=$(ls -d "${ANDROID_HOME}/ndk/"* | sort -V | tail -n 1)
    fi
fi
if [ -n "${ANDROID_NDK_HOME:-}" ]; then
    echo "✔ Found Android NDK : ${ANDROID_NDK_HOME}"
else
    echo "✖ Error: ANDROID_NDK_HOME not found."
    exit 1
fi

if ! command -v fyne &> /dev/null; then
    echo "✖ Error: Fyne CLI ('fyne') not found in \$PATH."
    exit 1
fi
echo "✔ Found Fyne CLI    : $(command -v fyne)"

export PATH="$HOME/.local/bin:$HOME/go/bin:$PATH"

# Ensure bundletool is installed (required by `fyne release` for .aab bundles)
if ! command -v bundletool &> /dev/null; then
    echo "Installing Google bundletool..."
    mkdir -p "$HOME/.local/share/bundletool" "$HOME/.local/bin"
    BT_URL=$(curl -fsSL https://api.github.com/repos/google/bundletool/releases/latest \
      | python3 -c "import sys, json; assets = json.load(sys.stdin).get('assets', []); print(next((a['browser_download_url'] for a in assets if a['name'].endswith('.jar')), ''))" 2>/dev/null || true)
    BT_URL="${BT_URL:-https://github.com/google/bundletool/releases/download/1.17.2/bundletool-all-1.17.2.jar}"
    curl -fL "$BT_URL" -o "$HOME/.local/share/bundletool/bundletool.jar"
    printf '#!/usr/bin/env bash\nexec java -jar "$HOME/.local/share/bundletool/bundletool.jar" "$@"\n' > "$HOME/.local/bin/bundletool"
    chmod +x "$HOME/.local/bin/bundletool"
fi
echo "✔ Found bundletool  : $(bundletool version) ($(command -v bundletool))"

# Ensure zip and unzip are installed (required by `fyne release` when assembling .aab modules)
for tool in zip unzip jarsigner; do
    if ! command -v "$tool" &> /dev/null; then
        echo "✖ Error: '$tool' not found in \$PATH."
        echo "  Install in WSL2 with: sudo apt update && sudo apt install -y zip unzip openjdk-17-jdk"
        exit 1
    fi
done

# Clean any leftover temp artifacts from an interrupted fyne release run
rm -rf tmpbundle *.apk-proto tmpbundle.zip

# ------------------------------------------------------------------------------
# 3. Pre-Build Quality Gate
# ------------------------------------------------------------------------------
echo "[1/4] Running Go test suite with race detector..."
go test -v -race ./...

echo "[2/4] Running WebAssembly static vet check..."
CGO_ENABLED=0 GOOS=js GOARCH=wasm go vet ./cmd/web ./internal/... ./models ./db ./ui ./api ./ai

# ------------------------------------------------------------------------------
# 4. Build & Sign Android App Bundle (.aab) via Fyne Release
# ------------------------------------------------------------------------------
echo "[3/4] Packaging signed Play Store bundle (.aab) via fyne release..."
mkdir -p "$DIST_DIR"
rm -f "${APP_DISPLAY_NAME}.aab" "$TARGET_AAB"

ICON_FLAG=()
if [ -f "$ICON_FILE" ]; then
    ICON_FLAG=(-icon "$ICON_FILE")
fi

# Note: In Fyne v1.7.x, if KEY_PASSWORD differs from STORE_PASSWORD, we sign with jarsigner directly after fyne builds the AAB
if [ "$KEY_PASSWORD" = "$STORE_PASSWORD" ]; then
    fyne release -os android \
        -appID "$PKG_NAME" \
        -name "$APP_DISPLAY_NAME" \
        -appVersion "$APP_VERSION" \
        -appBuild "$APP_BUILD" \
        "${ICON_FLAG[@]}" \
        -keyStore "$STORE_FILE" \
        -keyStorePass "$STORE_PASSWORD" \
        -keyName "$KEY_ALIAS"
else
    # Pass STORE_PASSWORD so Fyne signs if keypass==storepass or else re-sign explicitly below
    fyne release -os android \
        -appID "$PKG_NAME" \
        -name "$APP_DISPLAY_NAME" \
        -appVersion "$APP_VERSION" \
        -appBuild "$APP_BUILD" \
        "${ICON_FLAG[@]}" \
        -keyStore "$STORE_FILE" \
        -keyStorePass "$STORE_PASSWORD" \
        -keyName "$KEY_ALIAS" || true
fi

if [ ! -f "${APP_DISPLAY_NAME}.aab" ]; then
    echo "✖ Error: Expected '${APP_DISPLAY_NAME}.aab' from fyne release, but file was not created."
    exit 1
fi

mv -f "${APP_DISPLAY_NAME}.aab" "$TARGET_AAB"

# Fyne CLI v1.7.x hardcodes minSdkVersion=21; Play Automatic Protection requires >= 24.
# Patch base/manifest/AndroidManifest.xml, clear stale META-INF/*, and sign cleanly.
echo "✔ Enforcing android:minSdkVersion=${MIN_SDK_VERSION} in AAB manifest..."
go run ./tools/patch_aab_minsdk -aab "$TARGET_AAB" -minsdk "$MIN_SDK_VERSION"

echo "✔ Signing ${TARGET_AAB} with keystore alias '${KEY_ALIAS}'..."
jarsigner -keystore "$STORE_FILE" -storepass "$STORE_PASSWORD" -keypass "$KEY_PASSWORD" "$TARGET_AAB" "$KEY_ALIAS"

# ------------------------------------------------------------------------------
# 5. Verify Signature, Manifest & Record Build History
# ------------------------------------------------------------------------------
echo "[4/4] Verifying bundle signature, manifest minSdkVersion, and bundle structure..."
jarsigner -verify -verbose -certs "$TARGET_AAB"
go run ./tools/patch_aab_minsdk -aab "$TARGET_AAB" -minsdk "$MIN_SDK_VERSION" -verify-only
bundletool validate --bundle="$TARGET_AAB" > /dev/null

ls -lh "$TARGET_AAB"

# Persist bumped APP_VERSION and APP_BUILD only after build & verification pass.
persist_version_state "$SCRIPT_PATH" "$PROPS_FILE" "$APP_VERSION" "$APP_BUILD"
echo "✔ Saved updated defaults (APP_VERSION=${APP_VERSION}, APP_BUILD=${APP_BUILD}) in ${SCRIPT_PATH}"

TIMESTAMP=$(date -u +"%Y-%m-%dT%H:%M:%SZ")
if [ -f "$CMD_HISTORY_FILE" ]; then
    cat << EOF >> "$CMD_HISTORY_FILE"

### [${TIMESTAMP}] Play Store Beta Bundle (.aab)
- **App:** ${APP_DISPLAY_NAME} (${PKG_NAME})
- **Command:** \`./scripts/build_playstore_aab.sh\` (version=${APP_VERSION}, build=${APP_BUILD}, minSdkVersion=${MIN_SDK_VERSION})
- **Artifact:** \`${TARGET_AAB}\` (verified via \`jarsigner -verify\`, \`patch_aab_minsdk -verify-only\`, and \`bundletool validate\`)
EOF
fi

echo "=========================================================="
echo "✔ Signed Play Store Beta bundle ready -> ${TARGET_AAB}"
echo "  Next: Upload '${TARGET_AAB}' to Play Console -> Testing -> Closed testing"
echo "=========================================================="

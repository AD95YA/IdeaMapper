# IdeaMapper — Setup, Toolchain & Installation Guide

## 1. Development Environment Overview

IdeaMapper is engineered and verified on an **Ubuntu 24.04 LTS (Noble Numbat)** environment running on **WSL2** under Windows 11, with cross-platform targets for Desktop (Linux/Windows/macOS) and Android.

### Installed Tooling & Verified Versions
| Tool / Component | Version | Installation Path / Identifier |
| :--- | :--- | :--- |
| **Operating System** | Ubuntu 24.04.4 LTS (WSL2) | Linux Kernel 5.15+ |
| **Go (Golang)** | `go version go1.22.2 linux/amd64` | `/usr/bin/go` |
| **Fyne GUI Toolkit** | `v2.7.3` | `fyne.io/fyne/v2` |
| **Fyne CLI** | `v2.7.3` | `$HOME/go/bin/fyne` |
| **Java Development Kit** | OpenJDK `21.0.12.1` | `/usr/bin/java` |
| **Android SDK Tools** | `sdkmanager` v12.0 | `$HOME/Android/Sdk/cmdline-tools/latest/bin/sdkmanager` |
| **Android Platform** | Android 14 (`platforms;android-34`) | `$HOME/Android/Sdk/platforms/android-34` |
| **Android Build-Tools**| `34.0.0` (`aapt2`, `zipalign`) | `$HOME/Android/Sdk/build-tools/34.0.0` |
| **Android NDK** | `26.3.11579264` (NDK r26d LTS) | `$HOME/Android/Sdk/ndk/26.3.11579264` |
| **Android Platform-Tools** | `adb`, `fastboot` | `$HOME/Android/Sdk/platform-tools` |
| **Display Server** | Xwayland (`DISPLAY=:0`), Wayland (`wayland-0`) | WSLg Weston Desktop Integration |

---

## 2. Desktop Prerequisites & Dependencies

### Ubuntu / Debian Linux Host
To compile Fyne applications with native OpenGL/X11 bindings on Linux:

```bash
sudo apt update
sudo apt install -y libgl1-mesa-dev xorg-dev gcc pkg-config
```

### Clone & Download Dependencies
```bash
git clone https://github.com/abhokarikar/IdeaMapper.git
cd IdeaMapper
go mod download
```

---

## 3. Desktop, Web (WASM) & Android Multi-Platform Execution

### Run Desktop Directly
```bash
go run ./cmd/desktop
```

### Build & Serve WebAssembly (Web Target)
```bash
# Option A: Using Fyne CLI dev server
fyne serve --src ./cmd/web --http-port 8080

# Option B: Compile static WASM bundle + serve locally
./scripts/build_release_all.sh v0.6
python3 -m http.server -d releases/ideamapper-v0.6-web 8080
```
Then open `http://localhost:8080`. All notes are persisted immediately to browser `localStorage` and `IndexedDB`.

### Build All `v0.6` Targets (Android + Desktop + Web)
```bash
chmod +x scripts/build_release_all.sh
./scripts/build_release_all.sh v0.6
```
*Note: Cross-compiling the Windows `.exe` from Linux requires `sudo apt install -y gcc-mingw-w64-x86-64` (`scripts/build_release_all.sh` builds it automatically when present).*

### Desktop Keyboard Shortcuts
- `Esc` / `Alt+Left`: Navigate Back one level
- `Alt+Home`: Jump to Root Tabs
- `Ctrl+1` .. `Ctrl+4`: Switch tabs (`Ideas`, `Memories`, `Mind Map`, `Settings`)
- `Ctrl+S`: Sync Cloud (if signed in) or run Local Snapshot Backup
- `Ctrl+Q`: Graceful window close & application exit (Desktop)

### Run Complete Unit Test Suite & WASM Vet
```bash
go test -v -race ./...
CGO_ENABLED=0 GOOS=js GOARCH=wasm go vet ./cmd/web ./internal/... ./models ./db ./ui ./api ./ai
```

---

## 4. Google OAuth 2.0 Client ID Configuration (Optional Cloud Sync)

IdeaMapper runs **100% offline in Guest Mode by default**. To enable cross-device Google Drive `appDataFolder` sync across Desktop, Web, and Android:
1. Open [Google Cloud Console](https://console.cloud.google.com/), create or select a project, and enable the **Google Drive API**.
2. Under **APIs & Services → OAuth consent screen**, add scopes:
   - `https://www.googleapis.com/auth/drive.appdata`
   - `https://www.googleapis.com/auth/userinfo.email`
   - `https://www.googleapis.com/auth/userinfo.profile`
3. Create **OAuth 2.0 Client IDs**:
   - **Desktop / Loopback:** Application type *Desktop app* (allows `http://127.0.0.1:<port>/callback`).
   - **Web (WASM):** Application type *Web application*; add your Web origin (`http://localhost:8080` or production HTTPS URL) as both an Authorized JavaScript origin and Authorized redirect URI.
   - **Android:** Configure custom URI scheme `com.antigravity.ideamemoryapp:/oauth2redirect`.
4. Provide your Client ID via any of these methods:
   - **In-App Settings:** Settings → *Account & Cross-Device Cloud Sync* → *OAuth Client ID Configuration*.
   - **Environment Variable:**
     ```bash
     export IDEAMAPPER_GOOGLE_CLIENT_ID="your-client-id.apps.googleusercontent.com"
     export IDEAMAPPER_GOOGLE_CLIENT_SECRET="optional-desktop-secret"
     ```
   - **Build-Time Injection:**
     ```bash
     go build -ldflags "-X idea_app/internal/auth.DefaultClientID=your-id" ./cmd/desktop
     ```

---

## 5. Android SDK & NDK Toolchain Installation

Android compilation requires the Android SDK, platform tools, build tools, and the LLVM Clang-based NDK toolchain for CGo cross-compilation.

### Step 1: Download Android Command-Line Tools
```bash
mkdir -p $HOME/Android/Sdk/cmdline-tools
curl -L -o /tmp/cmdline-tools.zip https://dl.google.com/android/repository/commandlinetools-linux-11076708_latest.zip
unzip -q -o /tmp/cmdline-tools.zip -d /tmp/cmdline-extracted
mv /tmp/cmdline-extracted/cmdline-tools $HOME/Android/Sdk/cmdline-tools/latest
rm -rf /tmp/cmdline-extracted /tmp/cmdline-tools.zip
```

### Step 2: Install Required SDK Components & NDK r26d
```bash
yes | $HOME/Android/Sdk/cmdline-tools/latest/bin/sdkmanager --licenses
$HOME/Android/Sdk/cmdline-tools/latest/bin/sdkmanager \
  "platform-tools" \
  "platforms;android-34" \
  "build-tools;34.0.0" \
  "ndk;26.3.11579264"
```

### Step 3: Install Fyne CLI
```bash
go install fyne.io/fyne/v2/cmd/fyne@v2.7.3
```

### Step 4: Configure Persistent Environment Paths
Add the following to your `~/.bashrc`:
```bash
# Android SDK & NDK Configuration
export ANDROID_HOME="$HOME/Android/Sdk"
export ANDROID_NDK_HOME="$ANDROID_HOME/ndk/26.3.11579264"
export PATH="$PATH:$HOME/go/bin:$ANDROID_HOME/cmdline-tools/latest/bin:$ANDROID_HOME/platform-tools:$ANDROID_HOME/build-tools/34.0.0"
```
Reload environment:
```bash
source ~/.bashrc
```

---

## 6. Android APK Build & Sideloading

IdeaMapper provides automated build scripts ([`build_apk.sh`](file:///home/aditya/ai_projects/idea_app/build_apk.sh) and [`scripts/build_release_all.sh`](file:///home/aditya/ai_projects/idea_app/scripts/build_release_all.sh)) that discover SDK/NDK paths, run race-enabled tests, and trigger Fyne packaging:

```bash
chmod +x scripts/build_release_all.sh
./scripts/build_release_all.sh v0.6
```

### Manual Packaging Command
```bash
fyne package -os android -appID com.antigravity.ideamemoryapp -name "IdeaMapper" -appVersion 0.6.0 -icon Icon.png
```

### Sideload to Device via ADB
Connect your physical Android phone (with USB Debugging enabled) or start an emulator:
```bash
# Verify connected device
adb devices

# Install APK
adb install -r releases/ideamapper-v0.6.apk
```

---

## 7. Google Play Store Beta Release (`.aab`) & Keystore Setup

Google Play Store requires a cryptographically signed **Android App Bundle (`.aab`)** alongside compliant store listing graphics and Data Safety declarations. All `.apk` scripts remain intact; Play Store releases use [`scripts/build_playstore_aab.sh`](file:///home/aditya/ai_projects/idea_app/scripts/build_playstore_aab.sh).

### Step 1: Generate an Upload Keystore (`upload-keystore.jks`)
Create a local signing keystore inside the gitignored `keystore/` directory using JDK's `keytool`:

```bash
# Create gitignored keystore folder
mkdir -p keystore

# Generate a 2048-bit RSA PKCS12 upload key valid for 10,000 days (~27 years)
# Note: The alias ('upload') must match KEY_ALIAS in keystore.properties
keytool -genkeypair -v \
  -keystore keystore/upload-keystore.jks \
  -storetype PKCS12 \
  -keyalg RSA \
  -keysize 2048 \
  -validity 10000 \
  -alias upload
```
> **Security Note:** `.gitignore` strictly excludes `keystore/`, `*.jks`, `keystore.properties`, `*.aab`, and `dist/`. Never commit keystores, passwords, or `.aab` bundles to Git. Keep an encrypted offline backup of `upload-keystore.jks` in case you need Play App Signing recovery.

### Step 2: Configure Signing Credentials (`keystore.properties`)
Provide keystore credentials via a gitignored properties file or environment variables (environment variables always take precedence):

```bash
# Copy the example template into gitignored keystore.properties
cp keystore.properties.example keystore.properties
```

Edit `keystore.properties` with your signing values:
```ini
STORE_FILE=keystore/upload-keystore.jks
STORE_PASSWORD=your_keystore_password_here
KEY_ALIAS=upload
KEY_PASSWORD=your_key_password_here

# Semantic version, monotonically increasing Play Store versionCode (> 0), and minSdkVersion (>= 24)
APP_VERSION=0.6.0
APP_BUILD=6
MIN_SDK_VERSION=24
```
*Note: `scripts/build_playstore_aab.sh` automatically increments `APP_VERSION` (`0.7.9 -> 0.8.0 -> 0.8.1`) and `APP_BUILD` (`7 -> 8 -> 9`) on each successful Play Store `.aab` build, saving the updated values back into `scripts/build_playstore_aab.sh` (and `keystore.properties` if defined there). Google Play Automatic Protection requires `minSdkVersion >= 24`, while Fyne CLI v1.7.x hardcodes `MinSDK=21`; `build_playstore_aab.sh` invokes `tools/patch_aab_minsdk` to set `android:minSdkVersion=24` and re-signs cleanly with `jarsigner` regardless of whether `KEY_PASSWORD` matches `STORE_PASSWORD`.*

### Step 3: Generate Clean-Room Play Store Graphics (`playstore_assets/`)
IdeaMapper includes a zero-dependency Python generator ([`tools/gen_playstore_assets.py`](file:///home/aditya/ai_projects/idea_app/tools/gen_playstore_assets.py)) using only the Python 3 standard library (`zlib`, `struct`, `math`) to render store graphics:

```bash
# Generate 512x512 app icon and 1024x500 feature graphic
chmod +x tools/gen_playstore_assets.py
python3 tools/gen_playstore_assets.py

# Verify exact pixel dimensions and RGBA PNG headers
file playstore_assets/ic_launcher_512.png playstore_assets/feature_graphic_1024x500.png
```
Expected outputs:
- `playstore_assets/ic_launcher_512.png` (`512 × 512` RGBA PNG)
- `playstore_assets/feature_graphic_1024x500.png` (`1024 × 500` RGBA PNG)

### Step 4: Build, Sign & Verify `dist/ideamapper-beta.aab`
Run the automated Play Store release pipeline:

```bash
chmod +x scripts/build_playstore_aab.sh
./scripts/build_playstore_aab.sh
```
This script performs the following steps automatically:
1. Auto-detects `JAVA_HOME`, `ANDROID_HOME`, `ANDROID_NDK_HOME`, `fyne`, and `jarsigner` in WSL2/Linux.
2. Auto-increments `APP_VERSION` (base-10 patch rollover at `.9`, e.g., `0.7.9 -> 0.8.0 -> 0.8.1`) and `APP_BUILD` (`+1`), then runs pre-build quality gates (`go test -v -race ./...` and `CGO_ENABLED=0 GOOS=js GOARCH=wasm go vet ...`).
3. Builds the bundle via `fyne release -os android` (`com.antigravity.ideamemoryapp`) into `dist/ideamapper-beta.aab`.
4. Enforces `android:minSdkVersion=${MIN_SDK_VERSION}` (default `24` for Play Automatic Protection compatibility) using [`tools/patch_aab_minsdk`](file:///home/aditya/ai_projects/idea_app/tools/patch_aab_minsdk/main.go), strips stale `META-INF/*`, and signs with `jarsigner`.
5. Verifies the cryptographic signature (`jarsigner -verify`), manifest SDK floor (`patch_aab_minsdk -verify-only`), and bundle layout (`bundletool validate`), persists the bumped `APP_VERSION`/`APP_BUILD` back into `scripts/build_playstore_aab.sh` (and `keystore.properties` if present), and appends a timestamped entry to [`documents/04_COMMAND_HISTORY.md`](file:///home/aditya/ai_projects/idea_app/documents/04_COMMAND_HISTORY.md).

### Manual Verification & Git Safety Checks
```bash
# Manually verify .aab cryptographic signature and minSdkVersion (>= 24)
jarsigner -verify -verbose -certs dist/ideamapper-beta.aab
go run ./tools/patch_aab_minsdk -aab dist/ideamapper-beta.aab -minsdk 24 -verify-only
bundletool dump manifest --bundle=dist/ideamapper-beta.aab | head -n 3

# Confirm all secret/binary artifacts remain ignored before committing
git check-ignore -v keystore/upload-keystore.jks keystore.properties dist/ideamapper-beta.aab
```
Consult [`playstore_assets/PLAY_CONSOLE_CHECKLIST.md`](file:///home/aditya/ai_projects/idea_app/playstore_assets/PLAY_CONSOLE_CHECKLIST.md) for copy-ready Short/Full descriptions, permissions documentation, Data Safety answers, and Closed Testing release notes.

---

## 8. Configuration & Runtime Storage

- **Desktop Database Location:** `~/.idea_app/app.db`
- **Android Database Location:** Resolves via internal app storage sandbox URI (`/data/user/0/com.antigravity.ideamemoryapp/files/app.db`).
- **Gemini AI API Key:** Configurable in-app under **Settings ➔ Gemini AI Configuration** or via environment:
  ```bash
  export GEMINI_API_KEY="your-gemini-api-key"
  ```


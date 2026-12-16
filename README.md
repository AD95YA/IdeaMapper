# Mendu: IdeaMapper `v0.6` (Test Audience Release) 💡🧠💭

[![Release](https://img.shields.io/badge/Release-v0.6%20(Test%20Audience)-10B981?style=for-the-badge)](#)
[![Developed with Antigravity IDE](https://img.shields.io/badge/Developed%20with-Antigravity%20IDE-4285F4?style=for-the-badge&logo=google&logoColor=white)](https://deepmind.google)
[![Go Version](https://img.shields.io/badge/Go-1.22+-00ADD8?style=for-the-badge&logo=go&logoColor=white)](https://golang.org)
[![Fyne GUI](https://img.shields.io/badge/GUI-Fyne%20v2-29BEB0?style=for-the-badge)](https://fyne.io)
[![SQLite](https://img.shields.io/badge/Database-SQLite-003B57?style=for-the-badge&logo=sqlite&logoColor=white)](https://sqlite.org)
[![Gemini AI](https://img.shields.io/badge/AI-Google%20Gemini%202.5%20Flash-8E75B2?style=for-the-badge&logo=googlebard&logoColor=white)](https://deepmind.google/technologies/gemini/)
[![Platform](https://img.shields.io/badge/Platform-Linux%20%7C%20Android%20%7C%20WebAssembly%20%7C%20Windows%20%7C%20macOS-informational?style=for-the-badge)](#)

> **Map your thoughts, preserve your memories, and connect the sparks of your mind.**  
> IdeaMapper is an offline-first personal knowledge management, mind mapping, and memory journaling application built with **Go** and **Fyne**, enhanced with **Google Gemini 2.5 Flash AI**, and developed end-to-end using the **Antigravity IDE**.

<p align="left">
  <a href="https://www.buymeacoffee.com/abhokarikar"><img src="https://img.buymeacoffee.com/button-api/?text=Buy me a chai (no pressure!)&emoji=🍵&slug=abhokarikar&button_colour=5F7FFF&font_colour=ffffff&font_family=Comic&outline_colour=000000&coffee_colour=FFDD00" /></a>
</p>

---

## 📖 Table of Contents

- [Overview & Purpose](#-overview--purpose)
- [The Origin Story: How "Lifetime Access" Became a Monthly Rental (RIP Mindly)](#-the-origin-story-how-lifetime-access-became-a-monthly-rental-rip-mindly)
- [Why IdeaMapper? (How Useful It Can Be)](#-why-ideamapper-how-useful-it-can-be)
- [Key Features](#-key-features)
- [How to Best Use IdeaMapper (Workflow Guide)](#-how-to-best-use-ideamapper-workflow-guide)
- [Architecture & Tech Stack](#-architecture--tech-stack)
- [Project Structure](#-project-structure)
- [Getting Started](#-getting-started)
  - [Prerequisites](#prerequisites)
  - [Run on Desktop](#run-on-desktop-linux--macos--windows)
  - [Run Unit Tests](#run-unit-tests)
  - [Build Android APK](#build-android-apk)
- [Configuration & Settings](#-configuration--settings)
- [Privacy Policy (Google Play User Data Compliance)](#-privacy-policy-google-play-user-data-compliance)
- [Developed with Antigravity IDE](#-developed-with-antigravity-ide)
- [License](#-license)

---

## 🎯 Overview & Purpose

Human cognition is not a flat list or an isolated set of text files. When we brainstorm or reflect, our thoughts branch into deep sub-concepts, link back to past experiences, and spawn new questions. Traditional note-taking tools force users into rigid hierarchies or endless disconnected lists.

**IdeaMapper** (`com.antigravity.ideamemoryapp`) bridges this divide by providing a unified, graph-aware space to:
1. **Capture raw ideas** whenever inspiration strikes.
2. **Chronicle life memories and events** anchored across time.
3. **Deconstruct thoughts hierarchically** up to 6 levels of recursive sub-metadata with attachments.
4. **Interlink heterogeneous concepts** (Idea ↔ Memory, Idea ↔ Idea, Memory ↔ Memory) into an associative mind map.
5. **Amplify creativity with AI** by using Google Gemini 2.5 Flash directly inside any thought to spark fresh angles and actionable breakdowns.

---

## ☕ The Origin Story: How "Lifetime Access" Became a Monthly Rental (RIP Mindly)

Once upon a time in the mobile app ecosystem, a bizarre archaic word existed in dictionaries: **"Lifetime"**. It meant something would last, well... your lifetime.

Enter **Mindly** on Android — a genuinely brilliant visual mind-mapping tool that many of us happily opened our wallets for, paying real, hard-earned money to unlock permanent, "lifetime" access. Life was good, brainstorms were visual, and thoughts were safely organized in our pockets.

...Until the modern corporate playbook struck like clockwork:

1. **Step 1: The Midnight Heist.** Unceremoniously yank the beloved original app off the Google Play Store without so much as a courtesy wave goodbye.
2. **Step 2: The Redefined "Lifetime".** Inform loyal paying customers that their "lifetime" license apparently expired on an arbitrary Tuesday afternoon.
3. **Step 3: The Downgrade Disguised as an Upgrade.** Launch the glorious **Mindly v2** — a masterclass in modern product management that managed the incredible feat of offering **fewer features** than the original, but with the revolutionary new privilege of paying a recurring **monthly subscription** just to gaze upon your own thoughts! 🤡

Because nothing screams *"frictionless creative thinking"* quite like renting your own synapses back on a recurring installment plan.

### The Anti-Greed Manifesto 📜
IdeaMapper was forged out of sheer, unadulterated spite against this exact brand of rent-seeking corporate greed. 

- 🚫 **No subscriptions.** Ever.
- 🚫 **No "v2" rug-pulls.** Your purchase doesn't expire because you bought it with your own freedom.
- 🚫 **No feature downgrades masquerading as "streamlined UX".**
- 🚫 **Zero interest in taking advantage of users.** Period.

Your thoughts, ideas, and memories belong in a local SQLite database that sits on **your** device, under **your** control — not in some venture-backed growth model's recurring monthly projection. You paid nothing for this, and you will never be asked to pay rent for your own brain.

---

## 🌟 Why IdeaMapper? (How Useful It Can Be)

| Use Case | How IdeaMapper Helps |
| :--- | :--- |
| **Creative Thinkers & Writers** | Structure chaotic brain dumps into hierarchical layers of sub-thoughts, attach reference photos or documents, and let Gemini AI brainstorm unexplored plot hooks or thesis angles. |
| **Engineers & Architects** | Design systems from high-level concepts down to multi-tier technical specifications with attached blueprints and file paths. |
| **Journalers & Reflective Thinkers** | Maintain a chronological timeline of life memories and link them directly to the goals and ideas they inspired. |
| **Lifelong Learners & Researchers** | Map cross-disciplinary connections across different subjects, preserving context through named interlinks. |
| **Privacy & Sovereignty Advocates** | Enjoy 100% offline-first local SQLite storage with zero telemetry, complete with single-click JSON snapshot exports and optional Google Drive synchronization. |

---

## ✨ Key Features

### 1. 💡 Ideas Hub
- **Rapid Capture**: Create new ideas with titles, detailed markdown/plain text, icons, and priority flags.
- **Instant Search & Filtering**: Live search by keywords across titles and body descriptions, with a one-click **★ Starred Only** filter for high-priority initiatives.
- **Interactive Idea Cards**: View summaries and jump straight into full editing or exploration modes.

### 2. 💭 Memories & Timeline Journal
- **Chronological Grouping**: View life events organized by year and date in a readable timeline.
- **Emotional & Historical Context**: Star significant milestones, record detailed narratives, and attach related artifacts.
- **Bi-directional Associative Recall**: See every project or idea that stemmed from a specific memory.

### 3. 🌱 Recursive Multi-Level Sub-Thoughts (MetaData Tree)
- **Deep Nesting (Levels 1 to 6)**: Break any Idea, Memory, or Sub-Thought into child notes without arbitrary depth constraints.
- **Attachment Support**: Associate external file paths (`📎`) and photos (`📷`) with any level of the hierarchy.
- **Safe Cascading Deletions**: Powered by SQLite recursive triggers, ensuring clean cleanup of child branches when a parent is removed.

### 4. 🧠 InterLinks Mind Map Explorer
- **Heterogeneous Connections**: Connect an Idea to a Memory, an Idea to another Idea, or a Memory to a Memory.
- **Named Relationships**: Assign descriptive relationship names (e.g., *"Inspired By"*, *"Depends On"*, *"Contradicts"*, *"Sub-component of"*).
- **Embedded Relationship Notes**: Each link can carry its own dedicated metadata.
- **Graph Search**: Search connections by participant names or relationship types, with one-tap deep navigation into either connected node.

### 5. 🤖 Google Gemini 2.5 Flash AI Integration
- **Context-Aware Ideation**: Tap **"Ask Gemini AI"** on any Idea to automatically analyze its context and generate creative avenues, sub-thoughts, or solutions.
- **Configurable API Key**: Securely input and test your Gemini API key via the in-app Settings panel or pass it via the `GEMINI_API_KEY` environment variable.

### 6. ⚙️ Data Privacy, Backup & Google Drive Sync
- **Local JSON Export**: Generate structured JSON snapshots containing all starred ideas, memories, and multi-tier sub-metadata.
- **One-Click JSON Import**: Restore or merge existing JSON backups seamlessly into the SQLite database.
- **Google Drive Ready**: Built-in cloud sync scaffolding to store backup payloads securely in personal Google Drive storage.
- **Live Diagnostics**: Built-in system counters for total ideas, memories, and active links.

---

## 🚀 How to Best Use IdeaMapper (Workflow Guide)

To get the most out of IdeaMapper, follow this proven 5-step knowledge workflow:

```
[ Step 1: Capture ] ──> [ Step 2: Deconstruct ] ──> [ Step 3: Connect ] ──> [ Step 4: Expand ] ──> [ Step 5: Preserve ]
  Raw Ideas &             Recursive Sub-Notes         InterLink Mind Map        Gemini AI Prompts        Local/Cloud JSON
  Timeline Memories       Levels 1 through 6          Idea ⟷ Memory             Creative Sparks          Backup Snapshots
```

### Step 1: Capture Without Friction
- Whenever an idea or memory strikes, tap **Create Idea** (💡) or **Record Memory** (💭).
- Don't worry about perfection; capture the essence in the title and a brief description.
- Mark critical entries with the **★ Star** so they stand out in filtered views.

### Step 2: Deconstruct Complex Thoughts
- Open any Idea or Memory detail view.
- Under **Sub-Thoughts & Metadata**, click **Add Sub-Thought / Note**.
- Break the thought down into components (e.g., *Level 1: Market Research* ➔ *Level 2: Competitor Analysis* ➔ *Level 3: Feature Gaps*).
- Reference local design files or photos to keep everything in one context.

### Step 3: Weave the Mental Web (InterLinks)
- Navigate to the **InterLinks** section or the **Mind Map** tab (🧠).
- Connect current ideas to past memories that inspired them, or cross-link related concepts.
- Give the link an explicit relationship name (e.g., *"Feasibility Study For"* or *"Learned From Past Failure"*).

### Step 4: Break Mental Blocks with Gemini AI
- When stuck on an idea, open the detail view and click **🤖 Ask Gemini AI**.
- The app sends the title and description to Gemini 2.5 Flash, returning fresh perspectives, potential pitfalls, and creative extensions.
- Save the most promising suggestions directly into your sub-thought hierarchy.

### Step 5: Safeguard & Sync Your Data
- Periodically navigate to **Settings** (⚙).
- Click **Export JSON Backup** to save an offline snapshot of your important ideas and memories.
- Transfer this file across devices or import it anytime with **Import JSON Backup**.

---

## 🛠 Architecture & Tech Stack

```
idea_app/
├── main.go                     # Entrypoint & desktop/mobile storage resolution
├── models/                     # Core domain entities (Idea, Memory, InterLink, MetaData)
├── db/                         # ModernC SQLite driver, polymorphic schema & recursive triggers
├── ui/                         # Cross-platform Fyne v2 GUI tabs, modals, and views
├── ai/                         # Google Gemini 2.5 Flash API client
├── api/                        # Backup/restore serializers & Google Drive uploaders
└── build_apk.sh                # Automated Android packaging script
```

- **Runtime**: [Go (Golang)](https://golang.org) (v1.22+)
- **Cross-Platform GUI**: [Fyne v2](https://fyne.io) (OpenGL / Vulkan mobile & desktop canvas)
- **Database Engine**: [modernc.org/sqlite](https://gitlab.com/cznic/sqlite) (Pure Go, 100% CGo-free SQLite engine)
- **AI Synthesis**: [google.golang.org/genai](https://pkg.go.dev/google.golang.org/genai) (`gemini-2.5-flash`)
- **Android Target**: Android API 34 (Android 14) with NDK r26d Clang toolchain
- **Desktop Targets**: Linux (X11 / Wayland), macOS, and Windows

---

## 📁 Project Structure

```bash
idea_app/
├── releases/
│   ├── ideamapper-v0.6.apk          # Built Android APK (local artifact)
│   ├── ideamapper-v0.6-linux-amd64  # Built Linux Desktop binary (local artifact)
│   └── ideamapper-v0.6-web/         # Compiled WebAssembly bundle (local artifact)
├── scripts/
│   ├── build_release_all.sh         # Multi-platform v0.6 builder (Android + Desktop + Web)
│   └── log_command.sh               # Living command history logger
├── go.mod                           # Go module definition
├── go.sum                           # Dependency checksums
├── main.go                          # Mobile / default entrypoint
├── cmd/
│   ├── desktop/main.go              # Desktop entrypoint
│   └── web/main.go                  # WebAssembly (js/wasm) entrypoint
├── internal/
│   ├── appboot/                     # Shared bootstrap, shortcuts, close/quit lifecycle
│   ├── apperr/                      # Typed HTTP & domain error classification
│   ├── auth/                        # Optional Google OAuth 2.0 PKCE + session restore
│   ├── diaglog/                     # Bounded rotating logger (<=512 KB) & panic recovery
│   ├── locale/                      # POSIX C/C.UTF-8 locale normalization
│   ├── storage/                     # StorageProvider (SQLite native + WASM localStorage/IndexedDB)
│   └── sync/                        # Bidirectional Drive appDataFolder LWW + tombstones sync
├── documents/
│   ├── 01_APP_DESIGN_AND_ROADMAP.md # Unified v0.6 feature spec & v1.0 roadmap
│   ├── 02_SETUP_AND_INSTALLATION.md # Setup, Web serve, Android NDK & OAuth guide
│   ├── 03_PROMPTS_AND_DECISIONS.md  # Architectural Decision Records
│   ├── 04_COMMAND_HISTORY.md        # Auto-updated chronological command log
│   └── 05_LEGACY_COMMANDS_AND_CHANGES.md
├── models/
│   ├── models.go            # Domain structs (Idea, Memory, InterLink, MetaData)
│   └── uuid.go              # Crypto-grade random UUID generator
└── ui/
    ├── layout.go            # 4-tab bottom navigation layout
    ├── ideas_list.go        # Ideas dashboard, cards, and search
    ├── idea_detail.go       # Idea details, action bar & AI modal launcher
    ├── memories_list.go     # Memories timeline view with year-based grouping
    ├── memory_detail.go     # Memory detail and editing modal
    ├── metadata_view.go     # Recursive tree view for multi-level sub-thoughts
    ├── links_view.go        # Mind Map global connection browser
    ├── links_modal.go       # Link creation and navigation dialogs
    └── settings.go          # Gemini API key config, JSON backup & Drive sync
```

---

## 💻 Getting Started

### Prerequisites

Ensure you have [Go](https://go.dev/doc/install) (version 1.22 or later) installed on your system.

On Linux (Ubuntu/Debian), ensure graphics development libraries are available for Fyne:
```bash
sudo apt update
sudo apt install -y libgl1-mesa-dev xorg-dev gcc
```

### Run on Desktop / Web / Build Release `v0.6`

Clone the repository and launch or package **v0.6**:

```bash
# Desktop (Linux / macOS / Windows)
go run ./cmd/desktop

# WebAssembly (browser localStorage + IndexedDB persistence)
fyne serve --src ./cmd/web --http-port 8080

# Build all v0.6 artifacts (Desktop, Web, Android)
./scripts/build_release_all.sh v0.6
```

### Run Unit Tests

Execute the race-enabled unit test suite and WebAssembly static checks:

```bash
go test -v -race ./...
CGO_ENABLED=0 GOOS=js GOARCH=wasm go vet ./cmd/web ./internal/... ./models ./db ./ui ./api ./ai
```

### Install Android APK (`v0.6`)

After running `./scripts/build_release_all.sh v0.6`:
```bash
adb install -r releases/ideamapper-v0.6.apk
```

---

## ⚙️ Configuration & Settings

| Setting | Configuration Method | Description |
| :--- | :--- | :--- |
| **Gemini API Key** | In-App **Settings ➔ Gemini AI Configuration** or `export GEMINI_API_KEY="your-key"` | Unlocks AI-generated sub-thoughts via Gemini 2.5 Flash. |
| **Database Storage** | Automatic | Saved at `~/.idea_app/app.db` on Linux/macOS/Windows, or in the platform sandbox on Android (`com.antigravity.ideamemoryapp`). |
| **JSON Backup Path** | In-App File Chooser (Default: `~/ideamapper_backup.json`) | Target destination for offline portable snapshots. |

---

## 🔒 Privacy Policy (Google Play User Data Compliance)

**Effective Date:** December 16, 2026  
**Application:** Mendu: IdeaMapper (`com.antigravity.ideamemoryapp`)  
**Developer:** Aditya Bhokarikar (`AD95YA`)  
**Privacy Contact:** `aditya.bhokarikar@gmail.com` | Issue & Source Transparency: [github.com/AD95YA/IdeaMapper](https://github.com/AD95YA/IdeaMapper)

Mendu: IdeaMapper is built as an **offline-first, open-source** application designed in accordance with the [Google Play User Data Policy](https://support.google.com/googleplay/android-developer/answer/10144311). The developer does **not** operate any backend servers, analytics pipelines, ad networks, or user-tracking infrastructure, and **never collects, sells, rents, or shares** your personal or sensitive user data for advertising or monetization.

### 1. Personal, Sensitive & User Data Accessed

All core features run in **Guest / Offline Mode** by default without any account login. Below is a complete disclosure of every category of user and device data accessed or stored by the app:

| Data Category | Accessed / Stored? | Where It Lives & Retention | Purpose & User Control |
| :--- | :--- | :--- | :--- |
| **User Content** (Ideas, chronological Memories, 6-level MetaData sub-thoughts, InterLinks, file/image attachment references) | Yes (user-created locally) | Stored exclusively in your private local database (`app.db` inside Android app sandbox `/data/user/0/com.antigravity.ideamemoryapp/files/app.db` or `~/.idea_app/app.db` on Desktop; browser `localStorage`/`IndexedDB` on Web). | Powers your personal knowledge graph. Synced to your **private Google Drive AppData folder** only if you explicitly sign in. |
| **Google Account Identity** (`userinfo.email`, `userinfo.profile`, OAuth PKCE tokens) | Optional (opt-in only) | OAuth session tokens & profile display metadata stored locally in app preferences (`a.Preferences()` / browser storage). | Accessed **only** if you tap **Sign in to Sync Across Devices**. Used strictly to display your account badge and authenticate Drive `appDataFolder` sync. |
| **User-Supplied Gemini API Key** | Optional (opt-in only) | Stored locally in your device's app preferences (or environment variable `GEMINI_API_KEY`). | Sent directly to Google's Gemini API (`gemini-2.5-flash`) **only** when you tap **Ask Gemini AI** on an Idea. |
| **Local Backups & Thumbnails** | Yes (device-local) | Rolling 7-day daily snapshots (`backups/daily/*.json`, `*.db`) and downscaled `128×128` / `512×512` memory-cached thumbnails. | Prevents accidental data loss offline; automatically prunes daily backups older than the 7 most recent snapshots. |
| **Diagnostic Logs** (`ideamapper.log`) | Yes (device-local) | Local rotating log file strictly capped at **`<= 512 KB`** (current log + 1 rotated file on native; browser Console on Web). | Helps debug UI/sync errors via **Settings ➔ Diagnostic Logs**. Never uploaded or transmitted automatically. |
| **Advertising ID, Contacts, Location, Camera/Mic, SMS/Call Logs, Background Telemetry** | **No** | N/A — never requested, accessed, or collected. | IdeaMapper contains **zero** ads SDKs, analytics SDKs, or behavioral trackers. |

### 2. Device Permissions & Exact Purpose

IdeaMapper requests only the minimum OS permissions needed for user-initiated functionality:

- **`android.permission.INTERNET`**: Used **strictly on demand** when you explicitly invoke optional features (Google OAuth 2.0 sign-in, Google Drive `appDataFolder` sync, or **Ask Gemini AI**). No background telemetry, pings, or analytics requests are ever sent.
- **`android.permission.READ_EXTERNAL_STORAGE` / `WRITE_EXTERNAL_STORAGE`** (and OS file pickers): Accessed **strictly on user action** when you pick an image/file attachment for a sub-thought or import/export a manual `.json` backup file. The app never scans unrelated files on your device.

### 3. Third-Party Services & Data Sharing

The developer **never shares or transfers** your data to third parties or developer-controlled servers. Limited direct device-to-service communication happens **only when explicitly triggered by you** under those providers' terms:

1. **Google Drive REST API (`drive.appdata` scope):** When you opt into Google Sign-In, IdeaMapper reads and writes a single private sync file (`ideamapper_cloud_state.json`) inside your own Google Account's hidden **`appDataFolder`**. Neither the developer nor other apps can view or access that folder.
2. **Google Gemini API (`google.golang.org/genai`, `gemini-2.5-flash`):** When you supply your own API key and tap **Ask Gemini AI**, only the title/prompt text for that specific Idea is transmitted from your device to Google's Gemini API in accordance with [Google's Privacy Policy](https://policies.google.com/privacy) and the Gemini API Terms of Service.
3. **No Other Third-Party SDKs:** There are no third-party analytics (e.g., Firebase Analytics), crash reporters, or advertising SDKs bundled in the APK/AAB.

### 4. Data Handling & Security

- **Encryption in Transit:** All optional network communication (Google OAuth 2.0 with RFC 7636 PKCE, Google Drive AppData API, and Google Gemini API) is transmitted exclusively over **HTTPS / TLS**.
- **Isolation at Rest:** Local SQLite databases (`app.db`), preference keys, daily backups, and diagnostic logs reside inside your operating system's private application sandbox or user home directory.

### 5. Data Retention & User Deletion Rights

You maintain **100% ownership and control** over creation, export, retention, and deletion of all data:

- **In-App Deletion:** Deleting any Idea, Memory, MetaData node, or InterLink permanently deletes that record locally (via cascading SQLite triggers) and records a sync tombstone (`DeletedAtUTC`) so signed-in devices propagate deletions cleanly.
- **Disconnect / Delete Cloud Data:** Tap **Sign Out (Keep Local Data)** in Settings to purge local OAuth tokens immediately. To revoke Drive AppData access and delete `ideamapper_cloud_state.json` from Google Drive, visit [Google Account Third-Party Access (`myaccount.google.com/permissions`)](https://myaccount.google.com/permissions) or **Google Drive ➔ Settings ➔ Manage Apps ➔ IdeaMapper ➔ Delete hidden app data**.
- **Clear Local Data Completely:** Uninstalling IdeaMapper on Android, deleting `~/.idea_app/` on Desktop, or clearing site storage on Web permanently removes all local databases, daily backups, API keys, OAuth sessions, and diagnostic logs.
- **Account / Privacy Inquiries:** Because IdeaMapper has no developer-hosted accounts or servers, all personal data remains under your direct control. For any privacy questions or deletion assistance, contact **`aditya.bhokarikar@gmail.com`** or open an issue at [github.com/AD95YA/IdeaMapper](https://github.com/AD95YA/IdeaMapper).

### 6. Children's Privacy & Policy Updates

- IdeaMapper does not knowingly collect or solicit personal data from children under 13 (or the minimum legal age in your jurisdiction).
- Updates to this Privacy Policy will be published directly in this `README.md` with a revised **Effective Date** and summarized in release notes.

---

## ⚡ Developed with Antigravity IDE

IdeaMapper was designed, developed, architected, and packaged using **Antigravity IDE** — Google DeepMind's advanced agentic engineering platform.

### How Antigravity Accelerated IdeaMapper:
- **Autonomous Architecture & Refactoring**: Solved complex polymorphic schema migrations (converting flat notes into recursive 6-level sub-metadata with SQLite triggers) while preserving database integrity and zeroing out compile failures.
- **Full Cross-Package Test Automation**: Built unit test suites validating SQLite memory DSN configurations, foreign key cascade mechanics, and JSON import/export schemas.
- **Native GUI Engineering with Fyne**: Designed a responsive, mobile-first interface featuring 4 primary bottom navigation tabs, custom search filters, dialog workflows, and modal navigation.
- **End-to-End Android Compilation Pipeline**: Diagnosed cross-compilation requirements, installed Android SDK tools and NDK r26d Clang toolchains, configured environment paths, and packaged the production `IdeaMapper.apk`.
- **Chronological Accountability**: Maintained a complete, verified command audit log in `docs/COMMANDS_AND_CHANGES.md`.

---

## 📄 License

This project is licensed under the MIT License — see your repository license configuration for details.

---

<p align="center">
  <b>Built with ❤️ using Go, Fyne, and Antigravity IDE.</b><br>
  <i>Never lose a great idea or a treasured memory again.</i>
</p>

<p align="center">
  <a href="https://www.buymeacoffee.com/abhokarikar"><img src="https://img.buymeacoffee.com/button-api/?text=Buy me a chai (no pressure!)&emoji=🍵&slug=abhokarikar&button_colour=5F7FFF&font_colour=ffffff&font_family=Comic&outline_colour=000000&coffee_colour=FFDD00" /></a>
</p>

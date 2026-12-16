# Mendu: IdeaMapper `v0.6` (Test Audience Release) 💡🧠💭

[![Release](https://img.shields.io/badge/Release-v0.6%20(Test%20Audience)-10B981?style=for-the-badge)](#)
[![Developed with Antigravity IDE](https://img.shields.io/badge/Developed%20with-Antigravity%20IDE-4285F4?style=for-the-badge&logo=google&logoColor=white)](https://deepmind.google)
[![Go Version](https://img.shields.io/badge/Go-1.22+-00ADD8?style=for-the-badge&logo=go&logoColor=white)](https://golang.org)
[![Fyne GUI](https://img.shields.io/badge/GUI-Fyne%20v2-29BEB0?style=for-the-badge)](https://fyne.io)
[![SQLite](https://img.shields.io/badge/Database-SQLite-003B57?style=for-the-badge&logo=sqlite&logoColor=white)](https://sqlite.org)
[![Gemini AI](https://img.shields.io/badge/AI-Google%20Gemini%202.5%20Flash-8E75B2?style=for-the-badge&logo=googlebard&logoColor=white)](https://deepmind.google/technologies/gemini/)
[![Platform](https://img.shields.io/badge/Platform-Linux%20%7C%20Android%20%7C%20WebAssembly%20%7C%20Windows%20%7C%20macOS-informational?style=for-the-badge)](#)

> **Map your thoughts, preserve your memories, and connect the sparks of your mind.**  
> IdeaMapper is a **100% offline-first** personal knowledge management, mind mapping, and memory journaling application built with **Go** and **Fyne**, powered by local **SQLite** and portable **JSON backups/exports**, and developed end-to-end using the **Antigravity IDE**.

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
- [Future Enhancements](#-future-enhancements)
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
5. **Maintain 100% local ownership** via automatic daily SQLite + JSON snapshots and portable manual JSON exports/imports.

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
| **Creative Thinkers & Writers** | Structure chaotic brain dumps into hierarchical layers of sub-thoughts, attach reference photos or documents, and organize branches cleanly in tree and radial views. |
| **Engineers & Architects** | Design systems from high-level concepts down to multi-tier technical specifications with attached blueprints and file paths. |
| **Journalers & Reflective Thinkers** | Maintain a chronological timeline of life memories and link them directly to the goals and ideas they inspired. |
| **Lifelong Learners & Researchers** | Map cross-disciplinary connections across different subjects, preserving context through named interlinks. |
| **Privacy & Sovereignty Advocates** | Enjoy 100% offline-first local SQLite storage with zero network transmission, zero tracking, and single-click JSON & SQLite backup snapshots. |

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

### 5. ⚙️ 100% Local Data, SQLite Snapshots & JSON Backup/Export
- **Local SQLite Database**: Every Idea, Memory, sub-thought, and InterLink persists directly in a pure-Go embedded SQLite database (`app.db`).
- **Automated Daily Local Backups**: Automatically writes daily `.json` and raw `.db` snapshots on native builds with 7-day rolling pruning (`Backup Now (JSON + SQLite)` anytime in Settings).
- **One-Click JSON Export & Import**: Export portable `.json` snapshots or restore/merge existing JSON backups seamlessly into SQLite (and browser `localStorage` + `IndexedDB` on WebAssembly).
- **Live Diagnostics**: Built-in system counters and local size-capped (`<= 512 KB`) diagnostic log viewer in Settings.

> **Note on Online / AI Features:** Google Sign-In, Cloud Backups/Drive Sync, and AI API Key acceptance are intentionally **disabled** in this release so the app remains strictly offline and local-only. See [Future Enhancements](#-future-enhancements) below.

---

## 🚀 How to Best Use IdeaMapper (Workflow Guide)

To get the most out of IdeaMapper, follow this proven 4-step offline knowledge workflow:

```
[ Step 1: Capture ] ──> [ Step 2: Deconstruct ] ──> [ Step 3: Connect ] ──> [ Step 4: Preserve ]
  Raw Ideas &             Recursive Sub-Notes         InterLink Mind Map        Local SQLite &
  Timeline Memories       Levels 1 through 6          Idea ⟷ Memory             JSON Backup/Export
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

### Step 4: Safeguard Your Data Locally
- Periodically navigate to **Settings** (⚙).
- Tap **Backup Now (JSON + SQLite)** or **Export JSON Backup** to save an offline snapshot of your ideas and memories.
- Transfer your exported `.json` file across devices or restore anytime via **Import JSON Backup**.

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
| **Database Storage** | Automatic | Saved at `~/.idea_app/app.db` on Linux/macOS/Windows, Android app sandbox (`com.antigravity.ideamemoryapp`), or `localStorage`/`IndexedDB` on Web. |
| **Daily Local Backups** | In-App **Settings ➔ Backup Now (JSON + SQLite)** | Automatic 7-day rolling JSON + raw SQLite `.db` backups under `backups/daily/`. |
| **JSON Export / Import** | In-App **Settings ➔ Export / Import JSON Backup** | Portable offline `.json` backup export (`ideamapper_backup.json`) and restore. |
| **Online Sign-In, Cloud Sync & AI** | Disabled | Account login, cloud backups, and AI API key acceptance are disabled in this release and tracked under Future Enhancements. |

---

## 🗺️ Future Enhancements

The following capabilities are planned for a later release and are currently **disabled** so IdeaMapper stays strictly local and offline-first today:

- **Google Sign-In & Cloud Backups (Opt-In):** Cross-device synchronization backed by user-owned private cloud storage (`drive.appdata`) with explicit consent and conflict resolution.
- **AI Assistant & User API Key Integration:** Opt-in creative sub-thought generation with user-supplied AI API keys.
- **Database & Backup Encryption:** End-to-end encryption for synced payloads and encrypted-at-rest local SQLite/JSON archives.
- **Security Controls:** Biometric / PIN app lock, hardened key storage, and configurable inactivity locking.
- **Delete Account & Cloud Data Purge:** Self-service in-app **Delete Account** controls to permanently erase cloud backups, revoke OAuth grants, and wipe local/remote account state cleanly.

---

## 🔒 Privacy Policy (Google Play User Data Compliance)

**Effective Date:** December 16, 2026  
**Application:** Mendu: IdeaMapper (`com.antigravity.ideamemoryapp`)  
**Developer:** Aditya Bhokarikar (`AD95YA`)  
**Privacy Contact:** `aditya.bhokarikar@gmail.com` | Issue & Source Transparency: [github.com/AD95YA/IdeaMapper](https://github.com/AD95YA/IdeaMapper)

Mendu: IdeaMapper is built as a **100% offline, local-only, open-source** application designed in full compliance with the [Google Play User Data Policy](https://support.google.com/googleplay/android-developer/answer/10144311). The current release has **disabled all Google Sign-In, cloud backup/sync, and AI API key acceptance features**. The developer operates **zero backend servers, zero analytics pipelines, zero ad networks, and zero tracking SDKs**, and **does not collect, access off-device, sell, rent, or share** any personal or sensitive user data.

### 1. Personal, Sensitive & Device Data Disclosed

| Data Category | Collected / Transmitted Off-Device? | Where Stored Locally & Retention | Purpose & User Control |
| :--- | :--- | :--- | :--- |
| **User Content** (Ideas, chronological Memories, 6-level MetaData sub-thoughts, InterLinks, user-selected attachment file/image references) | **No** (100% local only) | Stored solely in your device's private SQLite database (`app.db` inside Android sandbox `/data/user/0/com.antigravity.ideamemoryapp/files/app.db` or `~/.idea_app/app.db` on Desktop; browser `localStorage`/`IndexedDB` on Web). | Powers your offline personal knowledge graph. Retained only until edited, deleted in-app, or uninstalled. |
| **Local Backups & Thumbnails** | **No** (100% local only) | Rolling 7-day daily local JSON + raw SQLite `.db` backups (`backups/daily/`), manual user-saved `.json` exports, and memory-cached downscaled thumbnails (`128×128` / `512×512`). | Prevents accidental data loss offline; rolling daily backups automatically delete snapshots older than the newest 7 dates. |
| **Diagnostic Logs** (`ideamapper.log`) | **No** (100% local only) | Local rotating log file strictly capped at **`<= 512 KB`** (active log + 1 rotated archive on native; browser Console on Web). | Assists local troubleshooting in **Settings ➔ Diagnostic Logs**. Never uploaded or shared automatically. |
| **Google Account Sign-In / Cloud Sync Data** | **Disabled** (Not active) | N/A — sign-in, OAuth flows, and cloud backups are disabled in this release. | Deferred to Future Enhancements; zero account or cloud API requests occur. |
| **AI Prompts / AI API Keys** | **Disabled** (Not accepted) | N/A — AI API key input and AI generation UI are disabled in this release. | Deferred to Future Enhancements; no prompts or API keys are accepted or transmitted. |
| **Advertising ID, Location, Contacts, Camera/Mic, SMS/Call Logs, Background Telemetry** | **No** | N/A — never requested, accessed, or collected. | Contains zero ad networks, analytics SDKs, or behavioral trackers. |

### 2. Device Permissions & Exact Purpose

- **`android.permission.READ_EXTERNAL_STORAGE` / `WRITE_EXTERNAL_STORAGE`** (and OS file pickers): Accessed **strictly when triggered by you** to attach a user-chosen photo/document to a sub-thought or to import/export a manual `.json` backup file. The app never scans or uploads unrelated files.
- **Network Access (`android.permission.INTERNET`):** Because Google Sign-In, Cloud Backups, and AI API integration are disabled in this release, IdeaMapper initiates **zero network calls** during normal usage and sends **zero user or device data** over the network.

### 3. Third-Party Services & Data Sharing

- **Zero Third-Party Sharing:** Because online sign-in, cloud storage, and AI API features are disabled in the current build, **no user or device data is shared with or transmitted to any third party**, SDK, or external server.
- **No Analytics or Ad SDKs:** No crash reporters, advertising IDs, or behavioral analytics libraries are present.

### 4. Data Security, Retention & Deletion Rights

- **Local Sandbox Isolation:** On Android, your SQLite database, daily backups, and logs live inside the OS-enforced private application directory (`/data/user/0/com.antigravity.ideamemoryapp/files/`). Planned future releases will add encrypted local/cloud storage, app lock security, and self-service **Delete Account** controls alongside opt-in cloud features.
- **Immediate User Deletion:**
  - **In-App Content Deletion:** Delete any Idea, Memory, MetaData node, or InterLink directly in the UI (cascading cleanly across child nodes via SQLite triggers).
  - **Complete Local Removal:** Uninstalling IdeaMapper on Android, deleting `~/.idea_app/` on Desktop, or clearing browser storage on Web permanently deletes all local SQLite databases, backups, and diagnostic logs.
- **Privacy Questions:** Contact **`aditya.bhokarikar@gmail.com`** or open an issue at [github.com/AD95YA/IdeaMapper](https://github.com/AD95YA/IdeaMapper).

### 5. Children's Privacy & Policy Updates

- IdeaMapper does not collect personal data from any user, including children under 13 (or the minimum legal age in your jurisdiction).
- Whenever disabled future enhancements (Google Sign-In, cloud backups, AI features, encryption, security, or Delete Account controls) are enabled in a later update, this Privacy Policy will be updated accordingly before release.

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

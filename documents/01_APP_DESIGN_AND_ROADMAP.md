# IdeaMapper — Application Design, Architecture & Roadmap

## 1. Executive Summary & Vision

**Mendu: IdeaMapper `v0.6` (Test Audience Release)** (`com.antigravity.ideamemoryapp`) is an offline-first, cross-platform personal knowledge management (PKM), mind mapping, and reflective memory journaling application running natively across **Android**, **Desktop (Linux/Windows/macOS)**, and **WebAssembly (WASM)**. Built with **Go** and **Fyne**, IdeaMapper bridges the cognitive gap between flat linear notes and spatial associative thinking.

### The Problem It Solves
Human brains think associatively and hierarchically. Standard note-taking software forces users into rigid flat lists or isolated text documents. Meanwhile, commercial mind-mapping applications (most notoriously **Mindly** on Android) rug-pulled paying users by removing lifetime purchases, killing original applications, and introducing stripped-down subscription paywalls. IdeaMapper was built as an enduring, anti-greed antidote: 100% offline-first, permanent, free of subscriptions or tracking, and entirely controlled by the user.

---

## 2. Release `v0.6` (Test Audience Release — Unified Scope)

All core knowledge-graph, performance, multi-platform, backup, authentication, cloud-sync, and reliability capabilities are consolidated into **v0.6**:

### Core PKM & Knowledge Graph
1. **💡 Ideas Hub (`ui/ideas_list.go`, `ui/idea_detail.go`)**:
   - Capture ideas with titles, descriptions, custom icon identifiers, and `★` importance flags.
   - Real-time keyword search and instant **★ Starred Only** filtering.
2. **💭 Memories & Timeline Journal (`ui/memories_list.go`, `ui/memory_detail.go`)**:
   - Date-anchored memories organized chronologically and grouped by year, bi-directionally linked to sparked ideas.
3. **🌱 Recursive 6-Level Sub-Thoughts (`ui/metadata_view.go`, `internal/storage/`)**:
   - Polymorphic `MetaData` tree supporting up to 6 nesting levels (`1 <= Level <= 6`) attachable to Ideas, Memories, InterLinks, or parent MetaData, with file (`📎`) and photo (`📷`) attachments.
   - Automatic recursive SQLite cascade deletion triggers guaranteeing zero orphaned records.
4. **🧠 Mind Map Explorer (`ui/links_view.go`, `ui/mindmap_ascii.go`, `ui/mindmap_radial.go`, `ui/links_modal.go`)**:
   - 3-way view switcher:
     - **🌳 Box-Drawing Hierarchy:** Crisp Unicode tree (`┌─`, `├─`, `└─`, `│`) with `[★]` Starred, `[📝]` Notes, `[🖼️]` Attachments, and `[⏳]` Solo/Unlinked thought badges.
     - **🪐 Interactive Radial Orbit:** Depth-graded colors (Levels 1–6), directional connectors, pan (`Dragged`) & mouse-wheel zoom (`Scrolled`), backed by `GraphicPrimitivePool` for zero per-frame allocations.
     - **🔗 Connections List:** Bidirectional `Idea ↔ Memory`, `Idea ↔ Idea`, `Memory ↔ Memory` search & management.
5. **🤖 Google Gemini 2.5 Flash AI (`ai/gemini.go`, `ui/settings.go`)**:
   - Context-aware AI sub-thought generation inside any Idea, expandable 3-step free AI Studio key guide, and one-tap **Copy Prompt** button.

### Mobile, Desktop & Web Experience
6. **🧭 Lock-Free Hierarchical Navigation (`ui/nav_stack.go`, `ui/swipe_container.go`)**:
   - Single persistent `<` (Back) and `⌂` (Home) controls, horizontally scrollable breadcrumb bar, Android hardware back (`KeyEscape`) binding, and Desktop shortcuts (`Esc` / `Alt+Left`, `Alt+Home`, `Ctrl+1..4`, `Ctrl+S`, `Ctrl+Q`).
   - Horizontal swipe tab switching with Mind Map canvas conflict guard (`EdgeSwipeZoneDP < 24dp`, `HeaderSwipeZoneDP < 55dp`).
   - Adaptive responsive layout across Mobile (`400x700`), Desktop (`960x720`), and WebAssembly browser viewports.
7. **⚡ Active-Orbit Performance & Async Thumbnails (`ui/metadata_view.go`, `ui/widget_pool.go`, `ui/image_cache.go`)**:
   - Active-orbit culling collapsing deep sub-trees until expanded or focused.
   - Bounded 50-item `LRUThumbnailCache` with async background downscaling (`128x128` orbit / `512x512` detail) protected by panic recovery.

### Multi-Platform Persistence, Backups & Cloud Sync
8. **💾 Unified `StorageProvider` (`internal/storage/`)**:
   - Pure-Go `modernc.org/sqlite` on Android & Desktop with idempotent schema column migrations (`updated_at_utc`, `deleted_at_utc`, sync `tombstones`).
   - Synchronous browser `localStorage` + async `IndexedDB` persistence (`//go:build js && wasm`) plus JS Blob `.json` download & `<input type="file">` upload hooks.
9. **📅 Daily Rolling Backups & Onboarding (`api/backup_scheduler.go`, `ui/onboarding.go`)**:
   - Automated daily JSON + raw `.db` snapshots on native devices with 7-day rolling pruning, plus first-launch JSON restore or starter workspace initialization.
10. **🔐 Optional Google OAuth 2.0 PKCE & Bidirectional Cloud Sync (`internal/auth/`, `internal/sync/`, `ui/merge_modal.go`)**:
    - 100% Guest/Offline default (never forced to log in).
    - Optional PKCE OAuth across Desktop (`127.0.0.1:<ephemeral>`), Android (custom URI), and Web (browser redirect + session restore).
    - Guest-to-Account Merge modal (`Merge Local + Cloud`, `Keep Cloud`, `Keep Local`) and real-time bidirectional Google Drive `appDataFolder` sync with Last-Write-Wins + Tombstones (`2s` debounce).
11. **🛡️ Custom Errors, Panic Recovery & Diagnostics (`internal/apperr/`, `internal/diaglog/`)**:
    - HTTP/domain typed errors (`AppError`), `RecoverPanic`/`RunSafely`/`GoSafely`, bounded rotating log files (`<= 512 KB` native / browser Console on WASM), POSIX locale normalization (`internal/locale`), and an in-app **Diagnostic Logs & Error Recovery** viewer in Settings.

---

## 3. Post-`v0.6` / `v1.0` Future Roadmap

- [ ] **Full-Text Search (SQLite FTS5)** across all descriptions, notes, and attachments.
- [ ] **Rich Markdown Rendering** (checklists, headers, code syntax highlighting).
- [ ] **Theme Customization** (Dark, Light, Solarized, AMOLED Black).
- [ ] **Biometric / PIN Security** for sensitive memories on Android.
- [ ] **End-to-End Encrypted Peer-to-Peer Sync** over local Wi-Fi / WebDAV.
- [ ] **Voice-to-Thought Audio Journaling** & **Local Semantic Embeddings** (Whisper.cpp / Gemma).
- [ ] **Universal Export** to Obsidian Markdown Vaults, OPML, GraphML, and PDF.

# IdeaMapper — Design Prompts, Decisions & Architecture Log

## 1. Project Genesis & Prompt Archive

### Prompt 1: Initial Inception (Phase 0)
> *"App to help you map all the thoughts and ideas in your brain."*
- **Outcome:** Initial repository layout established on Mar 28, 2026. SQLite database schema laid out for `ideas`, `memories`, `interlinks`, and initial notes stub.

### Prompt 2: Metadata Hierarchy Refactor (Phase 0 / Commit `72ae945`)
> *"renamed notes to metadata"*
- **Outcome:** Initiated the conceptual shift from flat one-dimensional "Notes" to a recursive, multi-level polymorphic "MetaData" tree supporting parent-child sub-thoughts up to 6 levels deep. Left database repositories and tests temporarily unaligned.

### Prompt 3: Compilation Fixes & Core Completion (Phase 1–3)
> *"Fix compilation errors and update unit tests for metadata, links, and triggers. Implement full detail views, hierarchical metadata, interlinks mind map, Gemini integration, and backup UI."*
- **Outcome:** Resolved connection pool deadlocks, enabled SQLite recursive triggers, updated GenAI client signatures for Gemini 2.5 Flash, implemented 4-tab Fyne bottom navigation, and built complete test suites.

### Prompt 4: Android Cross-Compilation & Packaging (Phase 5–7)
> *"Generate Android APK for physical device usage."*
- **Outcome:** Probed system toolchains, installed Android SDK command-line tools, platform `android-34`, build-tools `34.0.0`, and NDK `26.3.11579264` (r26d LTS). Created automated packaging script `build_apk.sh` and generated 174 MB universal multi-ABI `IdeaMapper.apk`.

### Prompt 5: Workspace Relocation (Phase 8)
> *"Migrate project from scratch directory to permanent development workspace."*
- **Outcome:** Transferred full project to `/home/aditya/ai_projects/idea_app`, preserving 100% of git history, build artifacts, test suites, and documentation.

### Prompt 6: README Documentation & Origin Story (Phase 9)
> *"create README.md file and give all details about the app and how to best use it... mention that this was specifically created as the Mindly app on android was unceremoniously taken down by its creators... Write this in a more sarcastic and creative manner."*
- **Outcome:** Authored comprehensive README with 5-step knowledge workflow guide, Antigravity IDE attribution, and the Anti-Greed Manifesto critiquing Mindly's corporate rug-pull. Resolved GitHub 100 MB file limit via `.gitignore` and pushed to GitHub.

### Prompt 7: Living Documentation & Auto-Update Enforcement (Phase 10)
> *"ensure all these files keep getting auto updated with relevant info for any future work"*
- **Outcome:** Built a multi-layered automated enforcement architecture: authored root `AGENTS.md` and `GEMINI.md` workspace rules, configured Antigravity lifecycle hooks in `.agent/hooks.json` via `scripts/hooks/pre_invocation.sh`, and provided `scripts/log_command.sh` to ensure all future agent turns and terminal operations continuously update `documents/`.

### Prompt 8: V2 Architecture Upgrade & Mobile Maturation (Phase 11)
> *"/plan Upgrade our existing V1 codebase of 'Mendu: IdeaMapper' to V2 covering Milestones 1 through 6: mobile navigation, performance optimization, upgraded mind map UI, daily backups & onboarding restore, Google Sign-In & Gemini onboarding, and edge-case unit tests & V2 APK release."*
- **Outcome:** Delivered all 6 milestones with zero regressions. All unit tests pass with Go race detector (`go test -v -race ./...`). Generated `releases/ideamapper-v2.apk`.

### Prompt 9: V3 Multi-Platform, Optional OAuth & Bidirectional Cloud Sync (Phase 12)
> *"/plan Upgrade our existing V1 & V2 codebase of 'Mendu: IdeaMapper' to V3 covering Multi-Platform targets (Desktop + Web/WASM + Android), Optional Cross-Platform Google OAuth + Guest-to-Cloud Merge, and Cross-Device Cloud Persistence."*
- **Outcome:** Delivered all 4 V3 milestones across `internal/storage`, `internal/diaglog`, `internal/auth`, `internal/sync`, `internal/appboot`, `cmd/desktop`, `cmd/web`, `mobile`, responsive UI shortcuts & pooled zoom/pan radial canvas, and `scripts/build_v3_all.sh`.

### Prompt 10: Back/Home Navigation Freeze Fix, Full UI Logging & Panic Recovery (Phase 13)
> *"the part of the UI circled in Red doesn't work. The app freezes completely after using it. Tried it in Desktop and Web versions both. Add logs to the entire application including UI components... Also add panic recovery and appropriate error handling with custom errors as per the HTTP responses / type of error."*
- **Outcome:** Diagnosed and fixed re-entrant mutex deadlock in `NavigationManager` (`Pop`, `PopToLevel`, `ResetToRoot`), eliminated destructive root tab rebuilds in `OnBack`, deduplicated breadcrumbs, added `internal/apperr` typed HTTP/domain errors, `internal/diaglog/recover.go` panic recovery (`RecoverPanic`, `RunSafely`, `GoSafely`), UI `SafeAction`/`ShowAppError`, full application & UI trace logging, and an in-app Settings Diagnostic Log inspector.

### Prompt 11: Consolidated `v0.6` Test Audience Release (Phase 15)
> *"This is a good enough working version to be released as an test audience release. Lets remove all the previous version numbers v1, v2 ,v3 and lets make this the v0.6 combine all the previous versions into this v0.6"*
- **Outcome:** Unified all prior version numbers (`v1`, `v2`, `v3`) into a single cohesive **`v0.6` (Test Audience Release)** across `models.AppVersion`, in-app Settings diagnostics/statistics, `scripts/build_release_all.sh`, `releases/ideamapper-v0.6*`, `README.md`, `.agent/rules/`, and `documents/`. Removed stale `v1`/`v2`/`v3` artifacts cleanly.

### Prompt 12: Google Play Store Closed Testing Beta Release Preparation (Phase 16)
> *"/plan Prepare this project for a Google Play Store Beta Release (Closed Testing track) while keeping our existing .apk release workflow intact."*
- **Outcome:** Confirmed Fyne v2.7.3 project (`fyne release -os android`), hardened `.gitignore` (`keystore/`, `*.jks`, `keystore.properties`, `*.aab`, `dist/`), added `keystore.properties.example`, implemented `scripts/build_playstore_aab.sh` with WSL2 JDK/SDK/NDK auto-detection and `jarsigner -verify`, built clean-room `tools/gen_playstore_assets.py`, generated `512x512` icon and `1024x500` feature graphic in `playstore_assets/`, and created `playstore_assets/PLAY_CONSOLE_CHECKLIST.md`.

### Prompt 13: Play Console `minSdkVersion >= 24` Requirement Fix (Phase 17)
> *"got error while publishing: Play automatic protection requires a minimum SDK version of 24 or higher. The uploaded app bundle has a minimum SDK version of 21. Update the minSdkVersion in your app's Android manifest or build.gradle file."*
- **Outcome:** Root-caused `fyne.io/tools@v1.7.5` hardcoding `binres.MinSDK = 21` and rejecting manual `<uses-sdk>` XML overrides. Added `tools/patch_aab_minsdk` (with race-tested unit tests) to rewrite `android:minSdkVersion` inside `base/manifest/AndroidManifest.xml` protobuf to `24` (configurable via `MIN_SDK_VERSION`), integrated it into `scripts/build_playstore_aab.sh` prior to `jarsigner` signing and `bundletool validate`, and updated setup/checklist documentation.

### Prompt 14: Auto-Incrementing `APP_VERSION` & `APP_BUILD` in Play Store Release Script (Phase 18)
> *"update the build_playstore_aab.sh to auto update in APP_VERSION AND APP_BUILD... ex: if APP_VERSION was 0.7.9 then APP_VERSION should become 0.8.0, but if it was already 0.8.0, then increase it to 0.8.1. Similarly update the APP_BUILD to value 8 if it was 7 else increase it to 9 if it was already 8. This should happen on each execution of this script only."*
- **Outcome:** Added `bump_semver` (`MAJOR.MINOR.PATCH` with decimal rollover `0.7.9 -> 0.8.0`, `0.8.0 -> 0.8.1`, `0.9.9 -> 1.0.0`), `bump_build` (`N -> N+1` using `10#` parsing), and atomic `persist_version_state` exclusively inside `scripts/build_playstore_aab.sh`. Versions only persist after build/patch/sign/verify steps pass so failed runs do not burn version codes.

### Prompt 15: Google Play User Data Compliant Privacy Policy in `README.md` (Phase 19)
> *"Add a Privacy policy to the README.md Make sure it is according to: User Data - Play Console Help... Provide full transparency about how you treat sensitive user and device data."*
- **Outcome:** Authored a comprehensive, Google Play User Data Policy-compliant Privacy Policy section inside `README.md` detailing developer identity/contact (`AD95YA` / `aditya.bhokarikar@gmail.com`), zero-telemetry offline-first guarantees, exact data access disclosures, least-privilege permissions, retention, and deletion controls.

### Prompt 16: Disable Google Sign-In, Cloud Backups & AI Key Acceptance (Local SQLite + JSON Only) (Phase 20)
> *"For now disable all google sign-ins and cloud backups. Give only sqlite and local json backup+export options. Also disable the AI API key acceptance for now. Add all these to future enhancement plans to be implemented on a later date. Plus mention that encryption, security and delete account features also to be added alongwith them."*
- **Outcome:** Disabled all active Google Sign-In, Google Drive cloud sync/backup hooks, and AI API key / "Ask Gemini AI" UI entry points across `internal/appboot`, `ui/settings.go`, `ui/idea_detail.go`, and `ui/nav_stack.go` while keeping local SQLite (`app.db`), daily SQLite+JSON backups, and manual JSON Export/Import 100% active. Added `ui/offline_only_test.go`, updated `README.md` (features, workflow, Future Enhancements, Privacy Policy), `documents/01_APP_DESIGN_AND_ROADMAP.md`, and `playstore_assets/PLAY_CONSOLE_CHECKLIST.md`.

---

## 2. Key Architectural Decisions & Trade-Offs

### ADR-01: Pure Go SQLite (`modernc.org/sqlite`) vs. CGo (`mattn/go-sqlite3`)
- **Context:** SQLite was needed for local embedded storage. Standard `mattn/go-sqlite3` requires CGo (`gcc`) for desktop compilation.
- **Decision:** Selected `modernc.org/sqlite`.
- **Rationale:** 100% pure Go implementation eliminates host C-compiler dependencies on desktop, guarantees lightning-fast compilation, and prevents glibc/musl version mismatches across different Linux distributions. CGo is reserved strictly for Android mobile cross-compilation where the NDK Clang toolchain is explicitly provided.

### ADR-02: Recursive SQLite Triggers for Polymorphic Cascading Deletes
- **Context:** MetaData nodes can be parented by an `Idea`, `Memory`, `InterLink`, or another `MetaData` node (up to 6 levels deep). When an Idea or root node is deleted, all descendant sub-thoughts and attachments must be purged.
- **Decision:** Implemented SQLite trigger `cascade_metadata_delete` with connection string flag `_pragma=recursive_triggers(1)`.
- **Rationale:** Rather than writing complex recursive delete traversals in Go application code (which risk race conditions and partial failures), SQLite natively executes recursive triggers in a single atomic transaction.

### ADR-03: Connection Pool Cursor Deadlock Resolution
- **Context:** In SQLite, iterating `sql.Rows` with `MaxOpenConns=1` holds a lock on the connection. Executing nested queries inside a `rows.Next()` loop caused `database is locked` deadlocks during test runs.
- **Decision:** Modified `GetMetaDataForParent` and `GetInterLinksForSource` to eagerly read all rows into memory slices and close the cursor before executing child queries.
- **Rationale:** Guarantees deterministic query completion in 0.009s with zero connection starvation.

### ADR-04: Google Gemini 2.5 Flash API for AI Expansion
- **Context:** The app required an AI model to assist users in brainstorming sub-thoughts and expanding ideas.
- **Decision:** Integrated `google.golang.org/genai` utilizing the `gemini-2.5-flash` model.
- **Rationale:** Gemini 2.5 Flash provides near-instant response latency with strong structured reasoning capabilities. Users provide their own API key, preserving privacy and keeping IdeaMapper free of ongoing infrastructure fees.

### ADR-05: Git Large File Size Management (100 MB Limit)
- **Context:** `IdeaMapper.apk` is 174 MB (multi-ABI universal APK). Pushing to GitHub caused rejection via pre-receive hook error `remote: error: File IdeaMapper.apk is 173.38 MB; this exceeds GitHub's file size limit of 100.00 MB`.
- **Decision:** Added `.gitignore` to ignore `*.apk`, `*.aab`, and local binaries; removed `IdeaMapper.apk` from git index while keeping the built file intact on disk.
- **Rationale:** Keeps repository clone speeds instant, respects GitHub policies, and allows users to build the APK locally via `./build_apk.sh` or download future releases from GitHub Releases.

### ADR-06: 4-Tab Bottom Navigation with Mobile-First Viewport
- **Context:** Designing an interface that feels equally native on Android touchscreens and desktop monitors.
- **Decision:** Configured Fyne `container.NewAppTabs` with `container.TabLocationBottom` (`Ideas`, `Memories`, `Mind Map`, `Settings`) and initialized desktop window dimensions to `400x700`.
- **Rationale:** Emulates modern mobile UX conventions while scaling cleanly to larger desktop monitors.

### ADR-07: Multi-Layered Living Documentation Enforcement
- **Context:** Project standards require that files in `documents/` (roadmap, setup, prompts/decisions, command history) remain continuously updated across future development turns without manual prompting.
- **Decision:** Implemented a three-tiered enforcement architecture:
  1. **Workspace Agent Rules (`AGENTS.md` & `GEMINI.md`):** Loaded unconditionally into Antigravity's system prompt on every turn, establishing mandatory living documentation rules.
  2. **Lifecycle Hooks (`.agent/hooks.json`):** Configured a `PreInvocation` hook (`scripts/hooks/pre_invocation.sh`) that injects a persistent workspace directive before every turn.
  3. **Automated Logging Utilities (`scripts/log_command.sh`):** Provides a 1-line shell script for atomic, formatted appending to `documents/04_COMMAND_HISTORY.md`.
- **Rationale:** Guarantees that any future AI agent or developer session operating in this repository maintains 100% documentation fidelity and auditability.

### ADR-08: V2 Mobile Navigation, Performance Culling & Active Orbits
- **Context:** V1 lacked hierarchical breadcrumb tracking, gesture tab switching had potential conflicts with graph panning, and deep 6-level trees risked UI allocation spikes on mobile devices.
- **Decision:**
  1. Implemented `NavigationManager` with `container.NewHScroll` breadcrumbs and Android hardware back hook mapping `KeyEscape` to stack pop rather than application exit.
  2. Designed `SwipeableTabs` with a strict `MindMapTabIndex` conflict guard reserving central canvas touch for panning while allowing edge (<24dp) and header swipes for tab changes.
  3. Introduced active-orbit culling in `metadata_view` and `mindmap_radial`, laying out only the focused node and direct children while lazy-loading sub-levels.
  4. Added `GraphicPrimitivePool` (sync.Pool for Circle, Line, Text) and `LRUThumbnailCache` for zero-allocation redraws and smooth image previews.
  5. Built automated dual-snapshot daily backups (JSON + SQLite) with rolling 7-day pruning.
- **Rationale:** Brings true native mobile fluency, responsive navigation, and rock-solid offline reliability to Android and desktop viewports.

### ADR-09: Unified `StorageProvider` Abstraction with WASM Browser Persistence & V2→V3 Migrations
- **Context:** `modernc.org/sqlite` / `modernc.org/libc` does not compile under `GOOS=js GOARCH=wasm`, and Web browsers have no OS filesystem for SQLite files.
- **Decision:** Extracted all repository persistence behind `internal/storage.Provider`, isolating `SQLiteProvider` under `//go:build !(js && wasm)` and building `WasmStorageProvider` (`//go:build js && wasm`) atop a shared pure-Go `MemoryStore` persisted synchronously to `localStorage` with async `IndexedDB` mirroring. Added automatic idempotent V2→V3 SQLite migrations (`updated_at_utc`, `deleted_at_utc`, and `AFTER DELETE` tombstone triggers) so V1/V2 FK cascade integrity remains intact (`attachments` cascade cleanly) while tracking sync tombstones.
- **Rationale:** 100% domain logic sharing across Android, Desktop, and WebAssembly with zero broken build tags.

### ADR-10: Cross-Platform Google OAuth PKCE & Dual Drive Transport (SDK + Compact WASM REST)
- **Context:** Users must never be forced to log in, while opt-in cloud sync must work identically across Desktop loopback, Android custom URI, and Web redirect without bloating `.wasm` size.
- **Decision:** Implemented optional RFC 7636 PKCE OAuth (`internal/auth`) with Guest Mode default and a 3-choice Guest-to-Account Merge dialog (`ui/merge_modal.go`). Implemented `DriveTransport` with `google.golang.org/api/drive/v3` on Native (`drive_native.go`) and lightweight REST `fetch` (`net/http`) on WASM (`drive_wasm.go`), paired with Last-Write-Wins + tombstone merge (`internal/sync/merge.go`) and 2s debounced mutation sync.
- **Rationale:** Keeps guest/offline usage friction-free, minimizes `.wasm` binary size, and resolves multi-device edits deterministically without data loss.

### ADR-11: Re-Entrant Navigation Lock Release, Custom `AppError` Classification & Panic Recovery
- **Context:** Clicking Back (`<-`), Home (`⌂`), or `<- Back` in detail views froze Desktop and Web builds because `NavigationManager.Pop()` / `ResetToRoot()` / `PopToLevel()` invoked `OnBack` callbacks while still holding `nm.mu.Lock()`, and list callers passed `BuildMainTabs()` which re-entered `nm.SetOnTabSelected()` / `nm.SetRootView()`.
- **Decision:**
  1. Mutate stack state and detach callbacks under `nm.mu.Lock()`, then call `nm.mu.Unlock()` BEFORE triggering any `OnBack()` callbacks or widget refreshes.
  2. Replace destructive full-tab rebuild `OnBack` closures with lightweight in-place `refreshList()` callbacks, and invoke `nav.Pop()` when deleting inside detail screens.
  3. Introduced `internal/apperr` (`FromHTTPResponse`, `Classify`, `UserMessage`) and `internal/diaglog/recover.go` (`RecoverPanic`, `RunSafely`, `GoSafely`), wired across OAuth, Drive REST/SDK, Gemini AI, storage, and UI callbacks (`ui.SafeAction`, `ui.ShowAppError`), plus a live log inspector in Settings.
- **Rationale:** Eliminates UI deadlocks on Desktop/Web/Android, prevents uncaught panics from crashing Fyne's event loop or WASM worker, and provides end-to-end execution traces across files, stderr, browser console, and in-app Settings.

### ADR-12: Protobuf Manifest `minSdkVersion >= 24` Patching (`tools/patch_aab_minsdk`) for Play Store `.aab`
- **Context:** Fyne CLI (`fyne.io/tools@v1.7.5`) hardcodes `const MinSDK = 21` inside `binres/sdk.go` (and `--min-sdk-version 21` in `android_resources.go`), and explicitly rejects manual `<uses-sdk>` entries inside `AndroidManifest.xml`. Google Play Console with Play Automatic Protection rejects `.aab` uploads with `minSdkVersion < 24`.
- **Decision:** Rather than relying on brittle local patches to read-only Go module cache (`~/go/pkg/mod`), implemented a pure-Go `protowire` manifest transformer (`tools/patch_aab_minsdk`) invoked automatically inside `scripts/build_playstore_aab.sh`. It parses `base/manifest/AndroidManifest.xml` (`aapt.pb.XmlNode`), updates `<uses-sdk android:minSdkVersion>`'s `int_decimal_value` (default `24`), strips stale `META-INF/*` entries, re-signs via `jarsigner`, and verifies via `patch_aab_minsdk -verify-only` + `bundletool validate`.
- **Rationale:** 100% reproducible across developer machines and CI without vendoring/forking Fyne CLI, preserving clean cryptographic signatures and `bundletool` compliance while keeping `.apk` workflows intact.

### ADR-13: Post-Verify Version Bump Persistence Scoped to `build_playstore_aab.sh`
- **Context:** Google Play Console rejects uploads reusing an existing `versionCode` (`APP_BUILD`). Manually bumping `APP_VERSION` and `APP_BUILD` before each `.aab` upload is error-prone.
- **Decision:** Compute `APP_VERSION` (base-10 `.9` patch rollover) and `APP_BUILD` (`+1`) at the start of `scripts/build_playstore_aab.sh`, pass them to `fyne release`, and atomically persist the new values back into `scripts/build_playstore_aab.sh` (and `keystore.properties` when present) only after `jarsigner -verify`, `patch_aab_minsdk -verify-only`, and `bundletool validate` succeed.
- **Rationale:** Prevents aborted/failed builds from skipping version numbers while leaving `.apk` and desktop release scripts untouched.

### ADR-14: Local-Only Release Enforcement (Deferring OAuth, Cloud Backups & AI Integration)
- **Context:** Early test releases require zero external account, cloud API, or AI key handling overhead, plus strict Play Store User Data parity while encryption, app-lock security, and self-service account deletion features are still unbuilt.
- **Decision:** Disabled UI and runtime startup wiring for Google Sign-In, Google Drive sync, and Gemini API key acceptance across `internal/appboot`, `ui/settings.go`, `ui/idea_detail.go`, and `ui/nav_stack.go`, keeping the underlying `internal/auth`, `internal/sync`, and `ai` packages isolated and unit-tested in-repo for future activation once encryption, security controls, and Delete Account flows are ready.
- **Rationale:** Guarantees zero accidental network transmissions or unencrypted credential collection today while keeping the future enhancement path clean and regression-tested.


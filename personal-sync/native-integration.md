# Native Aster integration handoff

## Baseline and scope

The current project is a Windows x64 unified patch against pinned upstream Aster 1.4.0, not a full source checkout. The existing local build loads `patches/*.patch` in sorted order; do not modify the installer, hardware controls or existing integrations for sync. The Node reference is **not** a runtime dependency in the intended native implementation. Port the storage contract and tests to a pure Rust service, with Ludusavi as an explicitly managed optional sidecar. Implement an independent subsequent patch, validate against both the pinned upstream and current unified patch, and only merge into a release after Windows tests.

### Existing code to reuse (reviewed at 327c9fc)

| Aster source after applying the existing patch | Reuse |
| --- | --- |
| `src-tauri/src/library/launchers.rs` | `fallback_achievements`, `hydra_db_unlocks`, `ascendara_watcher_earned`, `merge_kryoto_unlocks_from`, Steam schema/app ID readers. Add a read-only export returning canonical API IDs and their earned timestamps. |
| `src-tauri/src/library/level_db.rs` | Existing read-only Hydra LevelDB enumeration. Do not open a second writable database. |
| `src-tauri/src/launcher.rs` | Upstream `launch`, `spawn_tracker`, `watch_game_exit`, `finish`; queue preflight before process launch and post-exit only after verified end. |
| `src-tauri/src/achievement_events.rs` | Existing watch/observe path for local earned unlock events. Do not emit duplicate notifications for remote history. |
| `src-tauri/src/local_achievements.rs` | Existing local achievement reading, no account writes. |
| `src-tauri/src/model.rs` | `Game.steam_app_id`, launcher/source metadata, `Achievement.provider_id`. The latter is not always a Steam API ID; map explicitly, never infer from display strings. |
| `src-tauri/src/lib.rs` | Register new state and Tauri commands; start worker. |
| `src/views/Details.tsx`, `src/views/Settings.tsx`, `src/components/GameQuickMenu.tsx`, `src/types.ts` | Native game sync panel, settings, manual sync actions and typed command results. |

## Proposed new Rust modules

```text
src-tauri/src/personal_sync/
  mod.rs         # managed state, Tauri commands, worker queue
  identity.rs    # proven platform IDs, explicit confirmation of ambiguous matches
  ledger.rs      # immutable save/achievement metadata, DAG and conflict calculation
  storage.rs     # selected folder, local fs first, provider adapter later
  saves.rs       # Ludusavi CLI discovery, staged backup/restore, checksum verification
  achievements.rs # canonical achievement IDs and union, adapter read-only
  scheduler.rs   # prelaunch gate, verified exit queue, single-flight per game
  journal.rs     # machine-local restore recovery and device cursors
```

### Typed native API (pseudocode, not currently compiled)

```rust
// Separate personal settings from account/subscription and per-device state.
struct PersonalSyncSettings {
    enabled: bool, // off by default
    folder: PathBuf,
    saves: bool,
    achievements: bool,
    auto_before_launch: bool,
    auto_after_exit: bool,
}
struct SyncIdentity {
    canonical_game: String, // steam-1091500, never source-specific
    // no automatic match on title or placeholder app IDs such as 480
    verified: bool,
}
enum SyncState {
    Disabled, NoBackup, ReadyLocal, WaitingForCloud,
    LocalChanges, RemoteChanges, Conflict, Busy, Error(String)
}
struct SyncStatus {
    state: SyncState,
    local_base: Option<SnapshotId>,
    observed_heads: Vec<SnapshotId>,
    last_device: Option<String>,
    last_backup_at: Option<i64>,
    local_earned_count: usize,
    personal_earned_count: usize,
}

// Tauri commands: actual signatures must follow Aster's AppState patterns.
async fn personal_sync_settings() -> Result<PersonalSyncSettings, Error>;
async fn personal_sync_configure(settings: PersonalSyncSettings) -> Result<(), Error>;
async fn personal_sync_status(game_id: String) -> Result<SyncStatus, Error>;
async fn personal_sync_backup(game_id: String) -> Result<SyncStatus, Error>;
async fn personal_sync_restore(game_id: String, snapshot: SnapshotId, confirmed: bool)
    -> Result<SyncStatus, Error>;
async fn personal_sync_resolve(game_id: String, observed_heads: Vec<SnapshotId>, selected: SnapshotId)
    -> Result<SyncStatus, Error>;
```

### Launch and exit hooks

Do not block the UI thread or existing process tracking. First add manual-only controls and tests. Later move preflight to the asynchronous Tauri command/worker that precedes the synchronous upstream `launcher::launch`; don't insert async network requests in the low-level process or hotkey paths.

```rust
async fn request_play(game: Game) -> Result<(), LaunchError> {
    let id = personal_sync::identity(&game)?;
    if sync.enabled_for(&id) {
        let lock = sync.acquire_game_lock(&id).await?;
        // Capture snapshot of actual local state, not filesystem mtime alone.
        match sync.plan_before_launch(&id).await? {
            NoBackup | InSync | LocalOnly => {}
            RemoteOnly(head) => {
                // Only restore automatically after verifying clean local state,
                // all files hydrated, compatible save format and not running.
                sync.restore_transactionally(&id, head).await?;
            }
            Conflict(details) => return request_user_choice(details),
            PendingCloud | Error(_) => return offer_play_offline_without_overwrite(),
        }
        // Hold a session reservation through successful launch; release on failure.
    }
    existing_aster_launch(game)
}

fn on_verified_game_exit(game: Game, session: SessionId) {
    // In/after existing launcher::finish, only once for the real session end.
    // Collect current earned unlocks using existing read-only provider adapter.
    sync_worker.enqueue_once(game, session);
}

async fn sync_worker(job: Job) {
    let lock = acquire_game_lock(job.identity).await?;
    ensure_game_not_running(job.identity)?;
    collect_and_union_earned_achievements(job.identity).await?;
    // Compare latest visible heads against locally persisted base/cursor.
    // If branches diverge, preserve local snapshot and report conflict.
    // Don't apply changes to a launcher DB, a running title or a public profile.
    backup_and_publish(job.identity).await?;
}
```

### Save backend

1. Detect installed/verified Ludusavi, obtain paths from its documented CLI discovery (including portable installs, game roots and custom paths). Pin a tested compatible version. Do not silently download binaries.
2. Dry-run and preview selected files or registry keys, excluding executable binaries, launcher data, secrets and unrelated paths. Store explicit per-game root mapping. Validate before any read/write.
3. Back up versioned snapshots with content verification and durable publish markers. Store a device-local base independently of cloud.
4. Restore to staging; validate every relative path and hash, ensure no active processes, enforce allowed roots and save compatibility. Take a recoverable local pre-restore snapshot and journal before changing any live file. On failure, roll back; do not blindly copy whole game folders.
5. Integrate retention only after cloud confirmation/reachability and preserve ancestors needed for conflict detection. Do not call an asynchronous OneDrive folder write "uploaded".
6. Native conflict resolution should publish a new merge manifest with all observed conflicting parents (v2 schema), selected content, and a fresh expected-head check; never discard either previous revision automatically.

## Launcher-specific phases

| Launcher | First native integration | Later |
| --- | --- | --- |
| Hydra | Existing Aster read-only LevelDB/local watcher adapters and private ledger; Ludusavi backup | Optional compatible local achievement restore only if game format supports safe monotonic writes. No endpoint override, subscription impersonation, or official service interception. |
| Ascendara | Existing `achievements.ascendara.json` and custom game watcher readers; use local save discovery | Optional supported Ascendara plugin installed in user data, delegating to a versioned local authenticated API; use native menu/toast lifecycle events. |
| Kryoto | Read existing local earned achievement records and use common save backend | Implement provider's documented Patchbay API separately. Use official Settings > Cloud and reference protocol, token stored in Windows Credential Manager; preserve account settings. Never assume our v1 snapshot folder equals Kryoto's .ksave format. |
| Steam | Keep official Steam Cloud in charge by default; optional local private achievement display | Explicit opt-in backup only when it cannot race official cloud; never push achievements to Steam. |

Reference docs: [Kryoto Patchbay](https://github.com/Kryoto-Dev/kryoto-desktop/blob/v0.5.0/docs/patchbay.md), [Ascendara plugin API](https://www.ascendara.app/docs/plugins/api-reference), [Hydra watcher](https://github.com/hydralauncher/hydra/blob/v5.0.4/crates/hydra-core/src/achievement_watcher.rs), [Ludusavi](https://github.com/mtkennerly/ludusavi).

## Native UI contract

- Settings > Personal Sync: opt-in, folder chooser, device name, saves/achievements independently enabled, prelaunch/post-exit options, and status. Use standard Aster focus/navigation and localisation; no new global hotkeys.
- Game detail: last local snapshot, pending/conflict/ready state, device, manual Backup now and Restore version, earned progress and the local vs private ledger distinction.
- On a conflict use a controller-friendly choice dialog (compare, keep local, use cloud, play offline, cancel); never claim the result before verification.
- Never display a cloud success indicator solely because a network drive is configured or an API call was attempted.

## Implementation and acceptance

1. Port and unit-test v1 snapshot/achievement contract in Rust, add Windows safe path/reparse-point handling, stable device state and work queue.
2. Manual backup/export/preview in Aster with existing readers and validated game IDs, no automatic writes.
3. Verified Ludusavi restore, rollback journal, native settings/game panel and controller navigation.
4. Verified preflight/exit automation (including launch failures, launcher handoffs, games opened externally, crashes, and no duplicate jobs).
5. Official Kryoto endpoint + Ascendara plugin, independently versioned; optional per-format safe game restore after tests.
6. Smoke test existing patched 1.4.0 library/achievement/download handoffs and hardware controls, build Windows x64 locally, validate installer/rollback, then release.

No requirement to alter any other launcher, no mandatory external server, no public profile writes, no source overwrites. Keep sync as a separately reviewable patch. Do not mark the reference CLI as production-ready.

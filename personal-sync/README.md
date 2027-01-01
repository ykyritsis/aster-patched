# Aster Personal Sync — experimental reference implementation

**Not included in the current Aster executable or installer.** This is a runnable, dependency-free Node 24 prototype plus the native Rust/Tauri integration design. It does not modify Hydra, Ascendara, Kryoto or their subscription state. It is isolated from the production unified patch, so merging this reference folder alone cannot change the existing Aster Windows build.

Baseline inspected: `ykyritsis/aster-patched@327c9fc155325ebaef172d14c823e95952a747c0` (Aster 1.4.0; upstream `f452b5703689ad9f461e12cdbff5f66e0a17eb35`).

## Run the prototype

Requires Node 24, already required by the existing Aster build. No npm install, account, server or admin permissions. Choose a dedicated folder in OneDrive, Google Drive for Desktop, Dropbox or another mounted/synced folder. Make it available offline on both PCs. A local folder also works.

From the repository root, with the game closed, point at a **copy** of a game's save directory. Examples (PowerShell):

```powershell
$cloud = "$env:OneDrive\AsterSync"
$game = "steam-1091500"
node personal-sync/cli.mjs backup $cloud $game "C:\TestSaves\Cyberpunk" desktop
node personal-sync/cli.mjs status $cloud $game
```

After the folder provider has fully synchronised, use the ID printed by the backup or status command on the other PC:

```powershell
$cloud = "$env:OneDrive\AsterSync"
$game = "steam-1091500"
$id = "REPLACE_WITH_SNAPSHOT_ID"
node personal-sync/cli.mjs restore $cloud $game $id "C:\TestSaves\Restored"
```

The destination must be a new folder whose parent exists. This is intentionally **not** a live save restore. Inspect the staged files and use the game's supported restore workflow. To publish a subsequent snapshot, pass the previous snapshot ID explicitly:

```powershell
node personal-sync/cli.mjs backup $cloud $game "C:\TestSaves\Restored" rog-ally $id
```

If another PC publishes first, backup refuses a stale parent. If both offline devices publish independently, both revisions remain and status reports a conflict once both branches are visible. The prototype does not resolve competing branches automatically; restore either by ID to compare, and do not delete history or manually edit manifests. Resolution with multiple parents is a native implementation milestone. A successful backup only confirms local folder storage, not arrival at the remote cloud provider.

### Achievements

Import existing earned achievements only. Example input JSON, using canonical achievement API IDs and UTC epoch milliseconds (or null when no timestamp is known):

```json
[
  {"id": "example_earned_achievement", "unlockedAt": 1700000000000}
]
```

```powershell
node personal-sync/cli.mjs achievements-import $cloud $game desktop .\earned.json
node personal-sync/cli.mjs achievements-export $cloud $game
```

Read-only parser shortcuts:

```powershell
node personal-sync/cli.mjs achievements-provider $cloud $game desktop ascendara "C:\TestSaves\achievements.ascendara.json"
node personal-sync/cli.mjs achievements-provider $cloud $game rog-ally kryoto "C:\TestSaves\achievements.json"
```

The Ascendara watcher must contain a matching `appid`; Kryoto's selected local achievement store must contain that AppID. Both imports normalise API IDs to lowercase, matching Aster Patched's existing `Earned` mapping. The Hydra and Aster exporter envelopes are proposed native adapter contracts, not a claim that the existing executables can export them yet:

- `hydra-export`: `{ "appid": 1091500, "record": { "unlockedAchievements": [...], "achievements": [...] } }` from the existing read-only LevelDB adapter.
- `aster-export`: `{ "appid": 1091500, "achievements": [{ "steamApiId": "...", "unlocked": true, "unlockedAt": 1700000000000 }] }` from the existing canonical schema/unlock mapping. Never use a translated display name as an ID.

The ledger is private and does not publish to Steam, other account services or community leaderboards. The prototype does not write achievement data into games or launcher storage.

## Tests

```sh
node --test personal-sync/*.test.mjs
```

Tested on Linux with Node 24.24.0: save round-trip, parent/branch conflicts, existing destination protection, checksum corruption, path traversal, symlinks, incomplete cloud transfers, merged achievements and AppID-checked provider imports. On Windows, the symlink test may require Developer Mode; all functional tests should still run. No Windows executable or live cloud/provider test has been performed.

## Storage contract (v1)

```text
<chosen folder>/aster-personal-sync-v1/<canonical game id>/
  snapshots/<uuid>/manifest.json
  snapshots/<uuid>/files/<relative save path>
  staging/<uuid>/...
  unlocks/<uuid>.json
```

- Each save manifest has an immutable ID, parent, device, creation time and relative filenames with byte length and SHA-256. No shared mutable head file.
- Heads derive from the visible snapshot DAG. Missing parents or manifests are pending, not permission to overwrite. Two heads are a conflict.
- Unique immutable achievement batches are unioned by achievement ID; the earliest known timestamp wins. An unlocked entry cannot become locked through another device's import. No account credentials are stored.
- Files and registry data discovered by Ludusavi should eventually use logical root IDs rather than machine-specific paths. The prototype uses one explicit folder and excludes registry, deletion tombstones, empty-folder semantics, compression, incremental content deduplication, automatic retention and conflict resolution.
- This is trusted personal storage, not a hardened multi-user server. It does not encrypt files independently of the storage provider. Cloud clients may reorder uploads, leave placeholder files or report stale data; production needs hydration/commit confirmation, per-game locks, strong validation, staged rollback and provider-aware versions. Never use an actively changing game save.
- Explicit local-only metadata and logs must be kept separate from shared data. Do not sync complete launcher databases, executable files, tokens or credentials.

See [native-integration.md](native-integration.md) for the implementation handoff.

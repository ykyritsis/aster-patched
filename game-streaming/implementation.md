# Native implementation blueprint

## 0. Preserve patched Aster

Base: `0bc8aa71cc292f561b67ab799340e2cda9881409`. Aster 1.4.0 upstream pinned at `f452b5703689ad9f461e12cdbff5f66e0a17eb35`. Keep the current unified patch and hardware changes intact. The local builder collects `patches/*.patch` in name order. Once implementing native code, add a separate subsequent patch such as `aster-streaming-after-1.4.0.patch`, check against pinned upstream **plus** existing patch, and run Windows tests before release. This prep folder is independent.

### Actual source touchpoints

| File | Planned change |
| --- | --- |
| `src/aster.ts` | Add a separate `gameStreaming` builtin tab near Library, availability driven by detection; preserve tab order and existing Stremio ID. |
| `src/types.ts` | Add `gameStreaming` to BuiltinTab and separate remote host/game types; do not conflate with local `Game.installed`. |
| `src/App.tsx` | Add lazy `GameStreamingTab` with existing OnDemandView pattern, warm only when needed, handle own search and focus. |
| `src/views/GameStreamingTab.tsx` (new) | Game cover grid, host/filter picker, cached/offline state, controller focus and manual refresh; keep `StreamingTab.tsx` Stremio untouched. |
| `src/components/TabManager.tsx`, `src/components/SectionNavigation.tsx` | Reuse existing View/tab machinery, check order/migration, localisation, hide preference. |
| `src/asterApi.ts`, `src/store.ts` | Typed Tauri calls and independent remote store; expose capability only, avoid normal scanner/library rows. |
| `src-tauri/src/apps.rs` (existing patched detector) | Reuse/refactor read-only executable location helpers as appropriate; not all client software uses custom URI. Validate actual metadata and paths, don't execute registry command strings. |
| `src-tauri/src/lib.rs` | Add managed streaming state, register narrowly scoped commands; no installation/elevated helper. |
| `src-tauri/src/launcher.rs` | Existing `to_front`, `watch_front` and game session lifecycle inform focus return; **do not** register a remote game as running locally or count its playtime as local. |
| `src-tauri/src/guide.rs`, handheld controls | Check controller ownership and return focus with existing mechanisms. Never globally disable Armoury Crate or add controller filters/drivers for streaming. |

## 1. Proposed Rust modules

```text
src-tauri/src/game_streaming/
  mod.rs            # managed worker and allowlisted Tauri command facade
  detect.rs         # bounded existing-client discovery
  model.rs          # host/game identity, capabilities, snapshot freshness
  process.rs        # absolute trusted executable, non-shell argv, cwd, timeout/output cap
  cache.rs          # Aster-owned cached metadata and verified artwork copies
  sessions.rs       # local client/window lifecycle, focus return
  providers/
    nightjar.rs     # JSON interface 1
    moonlight.rs    # read-only host candidates, strict CSV
    vibelight.rs    # capability/platform gate; no implementation until verified
```

### Detection and provider interface (pseudocode only)

```rust
enum ClientKind { Nightjar, Moonlight, Vibelight }
struct ClientInstance {
    id: ClientInstanceId, // installation/profile identity, not just client kind
    kind: ClientKind,
    executable: PathBuf,  // backend-only, canonical existing trusted binary
    cwd: PathBuf,
    capabilities: ClientCapabilities,
}
struct RemoteHost {
    instance: ClientInstanceId,
    id: String, // existing client's stable host ID
    name: String,
    backend: Option<String>, // only when client explicitly reports it
    availability: Availability, // On / Playing / Away / Unpaired / Unknown
    can_wake: bool,
}
struct RemoteGame {
    instance: ClientInstanceId,
    host_id: String,
    transport_id: u32,
    app_uuid: Option<String>,
    name: String,
    hidden: bool,
    live: bool,
    artwork_key: Option<String>, // Aster-owned cache handle, never an untrusted raw path
}
trait StreamClient {
    async fn known_hosts(&self) -> Result<Vec<RemoteHost>, ProviderError>;
    async fn published_games(&self, host: &RemoteHost) -> Result<RemoteSnapshot, ProviderError>;
    async fn play(&self, game: &RemoteGame) -> Result<LocalSession, ProviderError>;
    // Optional capabilities; no provider install, configure or pair methods.
}
```

Read-only discovery: Windows user/machine registry locations for existing uninstall/App Paths entries and known protocol targets, known executable locations, validated Start Menu shortcuts/running executable paths, optional explicit existing executable selection. Explicit selection is not installation. Do not recurse disks, run arbitrary PATH entries, launch registry command lines, use cmd.exe/PowerShell/shell, run as admin or trust a filename alone. Verify expected executable path, product metadata and signature where available; uncertain unsigned portable executable needs explicit user trust. Reject symlinks/reparse points to unexpected target, nonlocal paths and changed executables. Detect missing executable and removed/changed profiles gracefully. No automatic replacement. Running processes must not be killed to discover or refresh.

Nightjar requires v8.0.2+ and interface 1. If absent or incompatible, do not update; show limited existing-client launch or hide unavailable integration. Moonlight capability probe uses documented CLI/version, read-only known host candidates; never use pairing fallback. Older/unknown versions get only proven features.

## 2. Data and privacy

Aster-owned cache (outside client folders): host and app identity, display names, timestamps, cover copies, freshness and user-local preferences. Device/profile-scoped keys: `(client_instance_id, host_id, app_uuid || transport_id)`. Do not use IP address or name as identity. Pure fixture code uses client kind for a **single test instance**; native key must include instance/profile identity. Do not merge hosts by name or IP or duplicate remote/local libraries. First show separate host entries; only combine if trustworthy identity equivalence is available. A title metadata match is artwork-only, never a launch identity or claim of installed status.

Read covers from existing provider-reported locations only after verifying canonical regular files under known client cache roots, byte/pixel limits, safe PNG/JPEG decoding, no symlinks/reparse points, no URL/network fallback from provider-supplied data. Copy approved bytes into Aster's artwork cache and use a bounded asset scheme. Moonlight `Boxart URL` is untrusted; if unavailable, use Aster's existing artwork lookup with user-correctable title or explicit verified Steam AppID. Avoid sending host names/IDs/IPs to metadata services.

Serve cached results on transient failures. Only a live, fully validated successful list is authoritative to remove games; hidden games stay hidden in the UI but must still be checked for name ambiguity. Aster writes only its own state/cache, not third-party configs or host APIs.

## 3. Narrow Tauri commands (proposed)

```rust
async fn game_streaming_clients() -> Result<Vec<ClientSummary>, Error>;
async fn game_streaming_hosts(client_id: ClientInstanceId) -> Result<Vec<RemoteHost>, Error>;
async fn game_streaming_refresh(client_id: ClientInstanceId, host_id: String) -> Result<RemoteSnapshot, Error>;
async fn game_streaming_play(game_key: RemoteGameKey) -> Result<LocalSessionId, Error>;
async fn game_streaming_session() -> Result<LocalSessionState, Error>;
// Optional later and explicitly user-initiated:
async fn game_streaming_wake(host_key: HostKey) -> Result<(), Error>;
// No installation, updates, settings mutation, admin API, pairing or generic quit command.
```

Frontend never supplies a raw executable, argv, URL, filesystem path or host address to the backend play command. Resolve selected key against current trusted instance and latest live library, verify state and process ownership, reject stale keys and duplicate Moonlight names. Execute the exact trusted executable with an argv array; no shell. Preserve profile working directory. Timeout listing (e.g. 12s Nightjar hosts, 25s game list with covers; validate Moonlight actual source timeouts and calibrate), cap stdout/stderr, no raw provider logs in telemetry, cancel only child query processes owned by Aster. On a launcher start, do not equate child exit code 0 with successful remote play; Nightjar documents cancelled start also returns 0. Do not track a long-running streaming process with the short listing timeout.

### State machine

```
No client -> Hidden (or neutral empty state)
Detected -> Discovering -> Known hosts
                    |-> Unpaired / unsupported / unreachable
Select host -> Refreshing -> Live library
                        |-> Cached / stale library
Play user action -> Revalidate -> Starting -> Client window active
                                      |-> refused / cancelled
End native streaming session -> Return focus if safe, refresh
```

Refresh on entering tab, manual refresh, or modest visible-only timer (start with 15s hosts / 60s library; bounded concurrency and backoff). Defer background queries during a stream; prevent stale responses from replacing fresher results. Never wake or switch hosts simply because a tab became visible. Nightjar may wake on explicit play; MVP may disable stale/away play until reachable, optional explicit wake later. User can use native client outside Aster.

### Focus and controller handoff

Open fullscreen existing client as a foreground app with direct args. Initially let it own rendering, audio and controller mapping. Do not embed, inject, reparent, change resolution, terminate others or disable global software. Aster releases its navigation/overlay focus while verified client window owns focus (reuse existing game/app handoff policies, don't classify it as local game). For Nightjar, observe underlying session using state where available; global disconnect is unsafe with preexisting streams, so leave via native UI. For Moonlight, process/window lifecycle only; no fabricated connection metric or remote running state. Restore Aster focus only when the Aster-launched session is confirmed ended and user has not switched to another application. Never quit remote game on Aster exit; never stop an independently launched client or host service.

## 4. UI behaviour

- Dedicated **Streaming** or **Game Streaming** tab with `gameStreaming` ID; Stremio unaffected. Display only if a supported existing client is detected unless user chooses an explicit empty tab.
- Host switcher, preferred existing client selector (Aster setting only), online/away/unpaired/unknown, cached indication, cards, remote title and artwork, manual refresh.
- If remote and local game match a verified platform ID, future optional "Play locally" vs "Stream from PC"; don't invent an AppID from title. No download/install/repair buttons.
- If no paired host, "No paired PCs in [client]" and optionally Open existing client. No pairing prompt inside Aster. No client detected: neutral empty state or hide.
- Use current client settings by default. Only the per-run no-quit-after setting override is recommended to keep games running; no persisted streaming profile mutation. Later per-run preset flags if asked and verified.
- Do not add remote achievements, playtime merge or Personal Cloud Sync dependency in phase one. Aster on the host is optional and not required for streaming.

## 5. Phased implementation and acceptance

1. **Nightjar only:** native detection, tests, host/game JSON parsing, cache, native tab, direct launch/focus return. No writes to client or host. Real test with Nightjar 8.3.1 on ROG Ally and already-paired Sunshine/Apollo/Vibepollo PCs; also older Nightjar and no client.
2. **Moonlight:** verified installed + portable discovery and host candidates, strict CSV, live list, title conflict protection, existing native confirmation. Test stable 6.2.0, mixed/duplicate titles, hidden games, multiple clients using different host profiles.
3. **Multi-client quality:** manual preferred client, per-instance identity, duplicate prevention without name guessing, refresh/backoff, verified artwork, stale/offline UI, controller and dock transitions. Vibelight only after supported Windows build verification; otherwise documented future platform integration.
4. **Optional capabilities:** user-triggered wake on explicit capability, exact-game remote quit only when current client and game permission support it; native disconnect remains preferred. No host-management scope creep.

### Test gates (beyond pure fixture suite)

- No client/no host/unpaired/locked/outdated client; no installation prompt, no arbitrary network probing, no accidental tab collision.
- Read-only detection has no config/registry changes from Aster; snapshot known paths before/after, separate expected native-client cache housekeeping. Host needs no Aster, no credentials and no management API usage.
- CLI timeout, malformed/oversized/truncated output, unsupported interfaces, missing/changed binary, invalid covers, stale host and duplicate app names fail closed; cannot execute CLI options supplied as host/app names or launch arbitrary binaries.
- Real authenticated list on Sunshine, Apollo and Vibepollo; pair independently via existing software before test. Distinct hosts, offline cache and empty live app list behave correctly.
- Launch/resume, cancel, already-running different game, network loss, no-quit-after, focus return, no double controller mapping; preexisting streams stay untouched. No game installed locally, no local playtime/achievement attribution.
- ROG Ally undocked/docked and Armoury Crate normal operation; all existing Hydra/Ascendara/Kryoto and Stremio tests remain green.
- Apply new patch after existing patch, build Windows x64 locally with original build script, run frontend/backend unit and smoke tests; no modifications to installer or driver controls for streaming.

## Implementation boundary

The Node fixture helpers establish parsing/argument semantics, not a Windows detection or execution implementation. They must not be wired into the production launcher. This research branch is safe to review independently of the current release.

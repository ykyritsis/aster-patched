# Native implementation status and validation

Branch: feature/game-streaming-preparation. Experimental only — do not release until the Windows gates below pass.

## Native code now in the patch

- Separate Streaming tab (`gameStreaming`), detected availability, saved tab ordering, host selection across Nightjar and Moonlight, remote-only cover grid, search and manual/visible refresh.
- Nightjar JSON interface 1 and Moonlight v6.2.0 CSV adapters with strict identity, bounded child output/timeouts, no shell, live revalidation, duplicate-name refusal and no-quit-after.
- Read-only standard installer path discovery, restricted Nightjar uninstall registration, read-only Moonlight QSettings host candidates. Neither provider is installed/updated, paired or configured by Aster. Third-party clients may independently maintain their existing caches.
- In-memory last successful library by client and host; stale libraries cannot launch. Nightjar existing cached PNG/JPEG covers under its known art folder, bounded dimensions and byte budgets; fallback to an unambiguous matching local Aster cover or initials. No extra artwork retrieval by Aster.
- Owned child process observation, client-open status (not a confirmed stream), controller input only in focused Aster view, conservative focus return. Native client owns rendering and controller. Only an explicit End stream confirmation requests a local window close. No remote quit, host admin API or local game/playtime attribution.

## Library and controller review

The tab uses Aster’s Library layout, SectionRibbon, theme colours, search dialog, loader and controller hints. LB/RB switch PCs and clients. The grid follows available space. Selection follows a game across refreshes. Stale replies are ignored when changing hosts. Cover lookup uses a single index of visible local games. The cache retains up to eight host catalogues in memory.

Moonlight v6.2.0 [matches CLI launches by title](https://github.com/moonlight-stream/moonlight-qt/blob/v6.2.0/app/cli/startstream.cpp). Its CSV Direct Launch field is metadata and no longer disables ordinary games. Duplicate or hidden entries and changed game identities remain guarded.

## End stream from Control Center

Open the Guide during an Aster-launched session. Select **End stream** and press A again. The action occupies the normal Close game slot. Back without confirming leaves the session alone. Aster requests a graceful Windows close only for the single visible top-level window previously seen in the foreground for the exact child process. The backend retains its process handle and checks the session token and window ownership again. Aster never uses Nightjar’s global disconnect, Moonlight’s host quit, simulated keystrokes or forced termination for this action.

Both launch commands use --no-quit-after. Aster waits up to eight seconds for local process exit. With the panel still open it then returns to Streaming. If the client stays open or a window cannot be identified, use the client’s own disconnect control. An already dismissed panel does not navigate on a late reply. Local process exit cannot prove the remote display or virtual monitor has recovered. The host controls that independently.

Source references include [Nightjar close-to-tray logic](https://github.com/RamazanKara/nightjar/blob/v8.3.1/protocol/desktop/src/app.rs), [Nightjar disconnect scope](https://github.com/RamazanKara/nightjar/blob/v8.3.1/docs/json-interface.md) and [Moonlight SDL session cleanup](https://github.com/moonlight-stream/moonlight-qt/blob/v6.2.0/app/streaming/session.cpp).

## Remaining work / limitations

- No Rust compiler, frontend dependencies, Windows or actual handheld were available in the implementation workspace. The patch was applied to a clean reconstruction of the relevant pinned upstream files plus the existing patch; it is not a verified Windows build.
- Discovery assumes normal installed locations and only one instance of each provider. Custom/portable Moonlight profile discovery, multiple same-provider installs and executable product/signature verification remain incomplete. Portable profiles detected in a standard path are not read or changed. Vibelight's Windows build is unverified and is not advertised.
- Cache is session-memory only; persistent cache, preferred-client settings, client-state API session ownership, artwork for Moonlight, full controller/guide/dock validation and robust backoff remain future work.
- Sunshine, Apollo, Vibepollo and Rubylight are compatibility candidates through already paired clients, not separately detected host software. Actual pairs must be tested. Only host-published apps are visible.
- Moonlight QSettings path/array and foreground behaviour are inferred from source and need Windows testing. A client handing off to another process may end the tracked child; do not interpret this as a successful or ended remote stream.
- Native Rust tests included in the patch are unexecuted in this environment.

## Checks actually run

- Node protocol and navigation tests passed (19 reference cases, 3 navigation tests and 4 Control Center tests with mocked native replies). Run `node --test game-streaming/*.test.mjs` with Node 24.
- Native patch `git diff --check` and `git apply --check`/apply against reconstructed patched baseline: passed.
- Changed TS/TSX files passed Babel syntax transformation. Type checking and live UI rendering remain unverified.

## Windows local acceptance

Use the repo's existing local build workflow on this experimental branch; do not install anything for streaming. Test with already installed clients and already paired host PCs only.

1. Clean apply of both patches to pinned upstream. Run `npm run build` and `cargo test --manifest-path src-tauri/Cargo.toml game_streaming` in the patched upstream checkout, then build Windows x64 by the normal local script.
2. No client installed: no Streaming tab; Stremio intact; normal library/integrations unchanged.
3. Nightjar 8.3.1: one or more existing paired hosts, games, hide flags, covers, a refused/older CLI, unavailable host, malformed output; direct play and exit via native controls.
4. Moonlight 6.2.0: confirm actual registry array keys and host UUIDs, list, case-insensitive duplicate names including hidden apps, direct play, native conflict confirmation and exit.
5. Multiple paired PCs and both clients: switch hosts/client without merging by name, refresh without overwriting a different host's catalogue, stale results not launchable.
6. On each existing Sunshine/Apollo/Vibepollo/Rubylight pairing available: play/resume, native cancel, network loss, existing running game, no automatic remote quit.
7. On ROG Ally, docked and undocked: navigate every action using controller; exit stream and restore Aster only when safe; switch to unrelated app during session and check Aster does not steal focus; Armoury Crate must remain unaffected.
8. Compare registry/config/install folders before and after: no direct Aster writes; distinguish client-managed runtime housekeeping.
9. Test End stream with each available client. Check cancellation, repeat presses, timeout, multiple windows, native prompts, interrupted connections, stale sessions and a separately launched client. Verify the remote game stays open where supported and inspect physical and virtual host displays after disconnect.
10. Confirm normal launcher integrations, local game tracking, tab management and Stremio work as before. No published release until these checks pass.

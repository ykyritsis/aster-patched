# Aster Game Streaming — experimental native integration

**Experimental native patch added on this branch; not a released or Windows-validated feature.** Branch baseline: `ykyritsis/aster-patched@0bc8aa71cc292f561b67ab799340e2cda9881409`; pinned upstream Aster 1.4.0 `f452b5703689ad9f461e12cdbff5f66e0a17eb35`. Researched 2027-01-01.

## Non-negotiable scope

Aster is the frontend for **existing software only**. No component manager, downloads, installations, driver/service setup, host administration, firewall/UPnP changes, credential extraction, pairing changes, config-file edits, game registration, remote game scanning through SMB/WMI, package updates or third-party executable patches. No Aster installation required on the host. Use existing paired connections and exposed app lists. Native clients may perform their own ordinary cache/session housekeeping; Aster must not write their configuration or launch unrelated tools on either PC.

- The feature must be usable entirely through controller, keyboard or mouse inside Aster once an existing client is paired.
- Only display the games/apps published to that client by the remote host. Do not promise the entire host's installed library.
- No compatible client: hide the tab by default; optional explicit tab preference may show a neutral "No compatible streaming client detected" empty state, **no install button/link/prompt**.
- Unpaired existing client: neutral status and optional **Open existing client** action only; do not offer an Aster pairing workflow.
- No host software identification claim unless its supported API reports it; the common transport alone cannot distinguish every fork.
- All play, wake (if enabled later), disconnect or targeted remote termination actions are user-initiated. No remote quit by automatic refresh or Aster exit.

## Important upstream finding

Aster 1.4.0 already reserves `streaming` for **Stremio**, not games: `src/aster.ts` labels it Stremio and `src/views/StreamingTab.tsx` implements cinema. Never reuse or rename that internal ID or modify its settings. Add a distinct `gameStreaming` tab titled **Streaming** (or **Game Streaming** if labels would collide). Keep cinema/Stremio and its saved tab order untouched.

## Files

- [Provider research](research.md) — exact version-tested source references and compatibility boundaries.
- [Native implementation plan](implementation.md) — Rust/Tauri frontend/backend architecture, commands, UX, tests and staged milestones.
- [contracts.mjs](contracts.mjs) — executable reference parser and launch-argument planner, with no process/network/filesystem access.
- [contracts.test.mjs](contracts.test.mjs) — synthetic protocol fixtures and negative tests.

Run the isolated contracts from repo root with Node 24 (already part of this repo's build tooling):

```sh
node --test game-streaming/contracts.test.mjs
```

The tests are **not** live-client or Windows integration tests. Node is not a shipped runtime. The native Rust/React implementation is in `patches/aster-streaming-after-1.4.0.patch` and is applied after the existing patch by the original builder. See [implementation status and validation](validation.md) for what is implemented and what remains. No client, server or installer files are included or distributed.

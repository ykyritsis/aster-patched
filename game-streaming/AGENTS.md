# Game streaming preparation

- Read README.md, research.md, and implementation.md before implementation.
- Build only on existing installed clients and already-paired hosts. No installation, updates, drivers, services, credentials, pairing, config writes, app registration, host-management API, network scans or installer changes.
- Keep Stremio's existing internal `streaming` tab unchanged; use separate `gameStreaming` ID.
- Preserve main's unified patch and other features. Implement separate native patch after current patch, test Windows before release.
- Never shell-execute provider strings; resolve trusted client instance and current game ID in backend, construct argument vector. No arbitrary paths/args from frontend.
- User-initiated stream actions only; distinguish local client session and remote game. Never automatically quit an existing stream or game.
- Run `node --test game-streaming/contracts.test.mjs` for reference semantics; port tests to Rust/TS when implementing.
- Label unverified Windows/host capabilities as unknown; no installation fallback.

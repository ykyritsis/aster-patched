# Provider research — installed-client-only integration

Status labels: **verified source** means read the stated version's code/docs; **inferred** means derived from source plus platform convention and needs Windows confirmation. No actual Windows client or remote host was run.

## 1. Nightjar — primary client

Latest stable `v8.3.1` on 2027-01-01, verified via GitHub releases API. Its JSON interface explicitly supports desktop launchers from 8.0.2; source/docs reviewed at the stable tag, not merely main.

| Purpose | Interface | Notes |
| --- | --- | --- |
| Hosts | `nightjar json hosts` | Saved PCs, stable host ID, on/playing/away/unpaired, optional current game, can_wake. |
| Library | `nightjar json games <host-id> --covers` | Stable app UUID if provided, numeric ID fallback; name, hidden, running, can_quit, cover path and live flag. Omitting --covers avoids extra fetches. |
| Play or resume | `nightjar --host <id> --app <uuid-or-name> --quit-on-exit --no-quit-after` | Paired host required. The per-run no-quit-after flag prevents auto-quit when leaving. Do not modify persisted settings. |
| Observe | `nightjar json state` or `state --watch` | Stream and last-second metrics, one stream selected when several are open; distinguish owned stream from preexisting. |
| Wake | `nightjar json wake <id>` | Optional future user action, only if host advertises can_wake. Existing client decides permission. |
| Disconnect | `nightjar json disconnect` | **Global across all Nightjar windows**. Do not call in MVP or automatically; use native stream control. |
| Quit game | `nightjar json quit <host-id> <app-uuid-or-id>` | Optional later, exact target + live can_quit + explicit confirmation. Never use bare quit. |
| Settings | `nightjar json settings` | Read-only query if useful; no settings changes. |
| Pairing | Not supported by JSON | Use existing paired PCs. No Aster pairing, migration, certificate copying or PIN reading. |

Protocol envelope: `interface: 1`, `ok`, `nightjar`, provider error code on failure. Exit 0 success, 1 provider refusal, 64 unsupported CLI. Treat unknown schema/interface or malformed stdout as failure, not empty library. Do not log raw stdout/stderr. Nightjar's state 'away' is not proof of sleep or power-off. Library `live:false` is cached and cannot establish reachability. In 8.3.0+ `can_quit` is provided; absence means false. The documented hosts JSON does not identify whether a host is Sunshine/Apollo/Vibepollo; label generically unless official metadata explicitly provides it.

**Windows detection evidence:**
- Official installer default `%LOCALAPPDATA%\Programs\Nightjar\nightjar.exe`; source also registers `HKCU\Software\Classes\rubylight\shell\open\command` and a known Inno uninstall entry with `InstallLocation`. Use only executable location, never execute registry command text.
- Portable ZIPs do not register the protocol; recognise existing trusted executable via registered shortcut/running process/exact known user-selected executable. If not discoverable, do not crawl drives.
- Config is `%APPDATA%\Nightjar\config`; there is no reason to read it directly because JSON is the public interface. Do not inspect certs, tokens or pairing identity.
- Cover output is a candidate local file, regardless of file extension. Read/copy only if containment and file type validation succeed. Never use arbitrary supplied paths as WebView URL or shell arguments.

Sources:
- [v8.3.1 release](https://github.com/RamazanKara/nightjar/releases/tag/v8.3.1)
- [JSON specification](https://github.com/RamazanKara/nightjar/blob/v8.3.1/docs/json-interface.md)
- [Frontend CLI](https://github.com/RamazanKara/nightjar/blob/v8.3.1/docs/FRONTENDS.md)
- [Windows installation/detection docs](https://github.com/RamazanKara/nightjar/blob/v8.3.1/protocol/desktop/README.md)
- [Windows installer registrations](https://github.com/RamazanKara/nightjar/blob/v8.3.1/protocol/desktop/packaging/windows/nightjar.iss)
- [JSON CLI implementation](https://github.com/RamazanKara/nightjar/blob/v8.3.1/protocol/desktop/src/cli/json.rs)

## 2. Moonlight Qt — secondary client

Latest stable checked: `v6.2.0` (2026-10-04). Unlike Nightjar, the stable CLI has **no command listing all paired hosts**. It supports list/play/pair/quit, but no Aster pairing or generic quit is needed.

| Purpose | Interface | Notes |
| --- | --- | --- |
| Discover known host candidates | Read-only QSettings lookup (see below) | Source-verified storage shape; current Windows path inferred from Qt convention. A registry row is not proof of pairing/live state. |
| Library | `Moonlight.exe list <host-UUID> --csv` | Stable release emits name, numeric ID, HDR, app collection, hidden, direct launch, boxart URL. Successfully authenticated list confirms reachability; do not probe arbitrary IPs. |
| Play | `Moonlight.exe stream <host-UUID> <exact app name> --no-quit-after` | v6.2.0 matches name case-insensitively, not numeric ID. Duplicate same-name apps (even hidden) must block direct launch. Native dialog handles an already-running different app; Aster must not confirm it. |
| Observe | No documented reliable CLI state/metrics equivalent | Observe only own local client session process/window. No inferred remote status or auto-quit. |
| Wake | Unverified as standalone CLI | Native client may offer wake; no custom Wake-on-LAN in MVP. |
| Quit | `quit <host>` is host-wide | Not safe as exact game termination; do not offer in Aster MVP. |
| Pair | CLI exists | Out of scope. Never run pair. |

CSV source directly embeds quoted names and URLs without escaping internal quote characters. That makes generic CSV parsing or naïve split-by-comma unsafe. Strictly parse the verified header and format; commas inside quoted names are valid; quotes/newlines that break the provider format require a stale/error result or open existing client. Do not prune previous library on malformed data. Do not launch based on an unverified ID, app name fallback, numeric ID or raw command line.

**Windows host enumeration proposal (read-only, no credentials):**
1. Standard native QSettings uses organisation `Moonlight Game Streaming Project` and application `Moonlight`; expected user registry path `HKCU\Software\Moonlight Game Streaming Project\Moonlight` (Qt convention). Read only `hosts\size`, numeric child `uuid` and `hostname` values. Prefer a nonempty `hostsbackup` array if present, matching stable source recovery policy, **without** performing recovery. Strict sizes and types, one-based QSettings array indexing to be checked on live Windows.
2. Existing portable `portable.dat` causes QSettings INI mode with current working directory as user/system scope. Expected profile file `<exe dir>\Moonlight Game Streaming Project\Moonlight.ini` (Qt convention, verify on a real portable build). Parse just hosts/hostsbackup fields; if unsupported, use the existing client's UI, no editing. Run CLI with the executable's own working directory so it keeps its existing profile. Do not create a marker or alternate profile.
3. Registry/home/path values are candidates; never read `srvcert`, private keys, tokens, MAC addresses or connection credentials. Do not cross-link host addresses from different clients.
4. Host ID and name are sufficient to call the installed client. Moonlight performs authentication and HTTPS certificate verification; Aster never connects directly to the host API, extracts pairing material or overrides certificate checks.
5. Moonlight may naturally update its own cache when it runs its supported list/stream CLI. Aster never writes any QSettings values directly. If user requires absolutely no client side-effects even from the client's own operation, use cached read-only records and launch only at user request (list refresh gated).

**Executable discovery:** `Moonlight.exe`, official WiX installer registration, Program Files/Moonlight installation candidate (verify exact directory from installed registry), existing shortcut/running process, optional existing portable executable browsing. Check product metadata/path, canonicalise and confirm the candidate, never execute uninstall commands or search untrusted current directories. The portable ZIP can be installed anywhere by the user; do not claim arbitrary portable discovery is guaranteed.

Sources:
- [v6.2.0 release](https://github.com/moonlight-stream/moonlight-qt/releases/tag/v6.2.0)
- [CLI flags](https://github.com/moonlight-stream/moonlight-qt/blob/v6.2.0/app/cli/commandlineparser.cpp)
- [CSV output](https://github.com/moonlight-stream/moonlight-qt/blob/v6.2.0/app/cli/listapps.cpp)
- [Name-based launch and native confirmation](https://github.com/moonlight-stream/moonlight-qt/blob/v6.2.0/app/cli/startstream.cpp)
- [QSettings hosts array and backup selection](https://github.com/moonlight-stream/moonlight-qt/blob/v6.2.0/app/backend/computermanager.cpp)
- [Host cache fields](https://github.com/moonlight-stream/moonlight-qt/blob/v6.2.0/app/backend/nvcomputer.cpp)
- [QSettings namespace and portable handling](https://github.com/moonlight-stream/moonlight-qt/blob/v6.2.0/app/main.cpp)
- [WiX installer](https://github.com/moonlight-stream/moonlight-qt/blob/v6.2.0/wix/Moonlight/Product.wxs)
- [Qt QSettings native storage convention](https://doc.qt.io/qt-6/qsettings.html)

## 3. Vibelight (xenstalker02) — conditional

Source supports upstream-style `list`, `stream`, `pair`, `quit`. Its README and installer target **Steam Deck / SteamOS Flatpak**, with an encrypted mic extension to its particular Vibepollo fork. GitHub's latest release endpoint returned 404; no supported stable Windows build was verified. Do not automatically identify a Moonlight executable as Vibelight, and do not show a Windows Vibelight option until a known Windows distribution and CLI are verified. Aster Patched's current output is Windows x64; Linux/Steam Deck adapter is future platform work, not part of MVP. Do not implement its mic extension or claim compatibility with every Vibepollo fork.

Sources: [README](https://github.com/xenstalker02/Vibelight/blob/master/README.md), [INSTALL](https://github.com/xenstalker02/Vibelight/blob/master/INSTALL.md), [CLI parser](https://github.com/xenstalker02/Vibelight/blob/master/app/cli/commandlineparser.cpp), [specific host fork](https://github.com/xenstalker02/Vibepollo).

## 4. Host implementations — no host agent or admin requests

Use the authorised client to talk to existing GameStream-compatible hosts. Sunshine, Apollo, Nonary's Vibepollo, and Rubylight are compatibility targets. Do not require Aster on those hosts or access their admin REST API, config files, credentials, virtual drivers, network settings or app registration. No SMB/WMI or remote install. The host is free to expose only a subset of its game library.

Nonary's published GameStream migration notes provide stable app UUID guidance: [Vibepollo docs](https://github.com/Nonary/Vibepollo/blob/master/docs/gamestream_migration.md). For classic hosts without UUID, keep numeric app IDs scoped by host and client. Other references: [Sunshine](https://github.com/LizardByte/Sunshine), [Apollo](https://github.com/ClassicOldSong/Apollo), [Rubylight](https://github.com/RamazanKara/Rubylight). Compatibility with each host version and client pair must be validated live; source compatibility is not a guarantee of active feature support.

## Research constraints

No network scan, personal network or device inspected, no live pairing or actual game stream, no Windows build, no current executable installations. Releases and source checked on 2027-01-01; re-pin and re-probe capability before implementing.

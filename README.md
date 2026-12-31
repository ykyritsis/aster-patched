<div align="center">

# Aster Patched · 1.4.0

**Unofficial Windows x64 patch set for [Aster 1.4.0](https://github.com/LoZazaMastro/Aster/releases/tag/1.4.0)**  
Native Hydra / Kryoto / Ascendara integration · Live ROG Ally / ROG Xbox Ally hardware controls · Apps Launchers row · Steam Big Picture guard · Artwork selector fixes

[![Latest Release](https://img.shields.io/github/v/release/ykyritsis/aster-patched?style=for-the-badge&color=5865F2&label=Latest%20Release)](https://github.com/ykyritsis/aster-patched/releases/latest)
[![Platform](https://img.shields.io/badge/Windows-x64-0078D6?style=for-the-badge&logo=windows)](https://github.com/ykyritsis/aster-patched/releases/latest)
[![Base](https://img.shields.io/badge/Aster-1.4.0-22C55E?style=for-the-badge)](https://github.com/LoZazaMastro/Aster/releases/tag/1.4.0)
[![License](https://img.shields.io/badge/License-GPL--3.0-orange?style=for-the-badge)](LICENSE)

[**Download Latest Prebuilt Release**](https://github.com/ykyritsis/aster-patched/releases/latest) · [**Patch List**](#patch-stack) · [**Build Locally**](#build-locally-optional)

</div>

> [!WARNING]
> **Unofficial build.** Restore the original executable with `Restore.bat` before updating to a newer official Aster release.

---

## Quick Install (1-Click, No PowerShell 7 Required)

1. Open the [**Latest Release**](https://github.com/ykyritsis/aster-patched/releases/latest) and download **`Aster-patched-1.4.0.zip`** under **Assets** *(not "Source code")*.
2. Extract all files to a folder.
3. Quit **Aster**.
4. Double-click **`Install.bat`** (auto-elevates via UAC) and press **`A`** + **Enter**.
5. Launch Aster normally.

> [!TIP]
> **Upgrading from an earlier patched 1.4.0 build?** Just run `Install.bat` — it automatically upgrades in place while preserving your verified `aster-original-1.4.0.bak` backup. Run **`Restore.bat`** at any time to revert to stock Aster 1.4.0.

---

## Features

### ROG Ally & ROG Xbox Ally
- **Live ASUS Hardware Controls (`ATKACPI`)** — Switch **Operating Mode** (`Silent` / `Performance` / `Turbo`), drag the **Power Limit (TDP)** slider (`Automatic` or `7 W – 35 W`), and toggle **Battery Care (80% limit)** with live battery percentage & remaining time right inside Aster's Control Center.
- **Handheld-First Control Center Defaults** — Automatically pins **Volume**, **Brightness**, **Operating mode**, **Power limit**, **Refresh rate**, and **Battery care** instead of desktop defaults.
- **Held Xbox Button to Aster Task View** — Dismisses Windows 11 25H2+ Task View and refocuses Aster's Task View cleanly instead of dropping you back to Aster Home.
- **Xbox Game Bar Quick Action** — One-click **Win + G** tile under Quick Settings → Performance.

### Native Hydra, Kryoto & Ascendara Integration
- **Full Library Coverage** — Shows installed titles alongside Hydra's library, Kryoto's saved shelves & download history, and Ascendara's **Play Later** & cached downloads.
- **Native Install / Uninstall Handoffs** — Opens the exact game page in Hydra (`--game shop:objectId --modal`), Kryoto (`kryoto://game/<slug>`), and Ascendara (`ascendara://game/<gameID>`).
- **Multi-Emulator Achievements & Metadata** — Reads Goldberg / `gbe_fork` / EMPRESS JSON and CODEX / RUNE / OnlineFix INI saves, with automatic Steam AppID & achievement schema fallback (so `0 / N` achievements and full store metadata load cleanly).
- **Playtime & Read-Only Download Progress** — Live playtime sync and read-only download progress mirroring directly into Aster's activity bar.

### Shell & Library Quality of Life
- **Apps → Launchers Row** — Always-on, read-only shelf under **Apps** listing all installed game launchers (`Steam`, `Epic Games`, `GOG Galaxy`, `EA`, `Ubisoft Connect`, `Battle.net`, `itch`, `Hydra`, `Kryoto`, `Ascendara`, `RecompLauncher`) with launch, focus, and close controls.
- **Steam Big Picture Background Guard** — Automatically exits Steam Big Picture Mode via `steam://close/bigpicture` if it opens in the background or minimized during any game launched from Aster (or after a Guide conflict), preventing background controller hijacking without closing Steam.
- **Artwork Selector Fix** — Square artworks (`512×512`, `1024×1024`, and near-square images) no longer appear under **Vertical cover** across SteamGridDB and all external providers; they appear strictly under **Square cover**.

---

## Patch Stack

All patches apply cleanly in order to upstream Aster `1.4.0` (`f452b5703689ad9f461e12cdbff5f66e0a17eb35`):

| Patch | Description |
| --- | --- |
| [`00-selection.patch`](patches/00-selection.patch) | Optional module toggle reader (`aster-patches-1.4.0.txt`) |
| [`06-ally-game-bar.patch`](patches/06-ally-game-bar.patch) | Xbox Game Bar (`Win + G`) quick action on ROG Ally |
| [`07-launcher-handoff.patch`](patches/07-launcher-handoff.patch) | Hydra, Kryoto & Ascendara handoffs, saved/Play Later libraries, multi-emulator achievements, metadata fallback & read-only download progress |
| [`08-ally-companion.patch`](patches/08-ally-companion.patch) | Live ROG Ally Operating Mode, TDP slider, 80% Battery Care & handheld Control Center defaults |
| [`09-ally-xbox-hold.patch`](patches/09-ally-xbox-hold.patch) | Held Xbox button to Aster Task View guard on Windows 11 25H2+ / ROG Xbox Ally |
| [`10-apps-launchers.patch`](patches/10-apps-launchers.patch) | Always-on read-only `Launchers` row under Apps |
| [`11-steam-big-picture-guard.patch`](patches/11-steam-big-picture-guard.patch) | Exits background/minimized Steam Big Picture Mode during gameplay |
| [`12-vertical-cover-no-square.patch`](patches/12-vertical-cover-no-square.patch) | Keeps square artworks out of Vertical cover across all artwork providers |
| [`13-launcher-polish.patch`](patches/13-launcher-polish.patch) | Allows Properties/Artwork editing on Launchers row (without removal) and shows real game name & cover art on external launcher downloads |

---

## Build Locally (Optional)

You only need this if you want to compile from source instead of downloading the prebuilt ZIP from [**Releases**](https://github.com/ykyritsis/aster-patched/releases/latest). Works on built-in **Windows PowerShell 5.1** (no PowerShell 7 required):

1. Install **Git**, **Node.js 24+**, and **Rust 1.100+ (`x86_64-pc-windows-msvc`)**.
2. Clone or download this repo and run **`Build.bat`**.
3. Run **`Install.bat`** from the generated output folder.

---

<div align="center">

Based on **Aster** by [LoZazaMastro](https://github.com/LoZazaMastro/Aster)  
[Notice](NOTICE.md) · [License](LICENSE) · [Credits](THIRD_PARTY.md) · [Build & Rollback Guide](docs/guide.md)

</div>

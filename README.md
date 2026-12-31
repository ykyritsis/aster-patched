<div align="center">

# Aster Patched · 1.4.0

**Unofficial Windows x64 staging patch for [Aster 1.4.0](https://github.com/LoZazaMastro/Aster/releases/tag/1.4.0)**  
One unified patch. ROG Ally and ROG Xbox Ally features activate automatically on ASUS handheld hardware only.

[![Latest Release](https://img.shields.io/github/v/release/ykyritsis/aster-patched?style=for-the-badge&color=5865F2&label=Latest%20Release)](https://github.com/ykyritsis/aster-patched/releases/latest)
[![Platform](https://img.shields.io/badge/Windows-x64-0078D6?style=for-the-badge&logo=windows)](https://github.com/ykyritsis/aster-patched/releases/latest)
[![Base](https://img.shields.io/badge/Aster-1.4.0-22C55E?style=for-the-badge)](https://github.com/LoZazaMastro/Aster/releases/tag/1.4.0)
[![License](https://img.shields.io/badge/License-GPL--3.0-orange?style=for-the-badge)](LICENSE)

[**Download Latest Release**](https://github.com/ykyritsis/aster-patched/releases/latest) · [**Unified Patch**](patches/aster-patched-1.4.0.patch) · [**Build & Rollback Guide**](docs/guide.md)

</div>

> [!WARNING]
> **Unofficial staging build.** Run `Restore.bat` before updating to a newer official Aster release.

---

## Install (1-Click)

1. Open the [**Latest Release**](https://github.com/ykyritsis/aster-patched/releases/latest) and download **`Aster-patched-1.4.0.zip`** under **Assets** *(not "Source code")*.
2. Extract all files and quit **Aster**.
3. Double-click **`Install.bat`** (auto-elevates, zero prompts, no PowerShell 7 required).
4. Open Aster normally.

> [!TIP]
> Re-running `Install.bat` upgrades in place while keeping your verified `aster-original-1.4.0.bak` backup. Double-click **`Restore.bat`** at any time to revert to stock Aster 1.4.0.

---

## What's Included

All changes live in a single patch ([`patches/aster-patched-1.4.0.patch`](patches/aster-patched-1.4.0.patch)) applied to upstream Aster `1.4.0` (`f452b5703689ad9f461e12cdbff5f66e0a17eb35`):

### All Windows PCs
- **Hydra, Kryoto & Ascendara Integration** — Native game-page install/uninstall handoffs, Kryoto saved shelves, Ascendara Play Later, multi-emulator achievements (`Goldberg`, `gbe_fork`, `EMPRESS`, `CODEX`, `RUNE`, `OnlineFix`), Steam AppID/metadata/achievement schema fallback, playtime sync, and read-only download progress with real game titles, artwork, and on-disk completion detection.
- **Apps → Launchers Row** — Always-on shelf under Apps listing installed game launchers (`Steam`, `Epic Games`, `GOG Galaxy`, `EA`, `Ubisoft Connect`, `Battle.net`, `itch`, `Hydra`, `Kryoto`, `Ascendara`, `RecompLauncher`) with Properties/Artwork editing and removal blocked.
- **Steam Big Picture Background Guard** — Cleanly exits Steam Big Picture Mode via `steam://close/bigpicture` if it opens in the background or minimized during any game launched from Aster.
- **Artwork Selector Fix** — Keeps square artworks (`512x512`, `1024x1024`, near-square) out of Vertical cover across all artwork providers.

### ROG Ally & ROG Xbox Ally Only (Auto-Detected by Hardware)
- **Live ASUS `ATKACPI` Controls** — Interactive **Operating Mode** (`Silent` / `Performance` / `Turbo`), **Power Limit (TDP)** slider (`Automatic` or `7 W - 35 W`), and **Battery Care (80% limit)** toggle with live battery status.
- **Handheld Control Center Defaults** — Automatically pins Volume, Brightness, Operating mode, Power limit, Refresh rate, and Battery care.
- **Held Xbox Button to Aster Task View** — Dismisses Windows 11 25H2+ Task View on held Xbox button and keeps Aster's Task View focused.
- **Xbox Game Bar Quick Action** — One-click `Win + G` tile under Quick Settings → Performance.

---

<div align="center">

Based on **Aster** by [LoZazaMastro](https://github.com/LoZazaMastro/Aster)  
[Notice](NOTICE.md) · [License](LICENSE) · [Credits](THIRD_PARTY.md) · [Build & Rollback Guide](docs/guide.md)

</div>

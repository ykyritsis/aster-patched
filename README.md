<div align="center">

# Aster Patched · 1.4.0

**Staging and testing patch set for [Aster 1.4.0](https://github.com/LoZazaMastro/Aster/releases/tag/1.4.0)**  
Each patch is isolated and ordered so features and integrations can be tested on real hardware before going upstream into Aster.

[![Latest Release](https://img.shields.io/github/v/release/ykyritsis/aster-patched?style=for-the-badge&color=5865F2&label=Latest%20Release)](https://github.com/ykyritsis/aster-patched/releases/latest)
[![Platform](https://img.shields.io/badge/Windows-x64-0078D6?style=for-the-badge&logo=windows)](https://github.com/ykyritsis/aster-patched/releases/latest)
[![Base](https://img.shields.io/badge/Aster-1.4.0-22C55E?style=for-the-badge)](https://github.com/LoZazaMastro/Aster/releases/tag/1.4.0)
[![License](https://img.shields.io/badge/License-GPL--3.0-orange?style=for-the-badge)](LICENSE)

[**Download Latest Release**](https://github.com/ykyritsis/aster-patched/releases/latest) · [**Patch Stack**](#patch-stack) · [**Build & Rollback Guide**](docs/guide.md)

</div>

> [!WARNING]
> **Unofficial staging build.** Restore the original executable with `Restore.bat` before updating to a newer official Aster release.

---

## Quick Install

1. Open the [**Latest Release**](https://github.com/ykyritsis/aster-patched/releases/latest) and download **`Aster-patched-1.4.0.zip`** under **Assets** *(not "Source code")*.
2. Extract all files to a folder.
3. Quit **Aster**.
4. Double-click **`Install.bat`** (auto-elevates via UAC, works on built-in Windows PowerShell 5.1) and press **`A`** + **Enter**.
5. Open Aster normally.

> [!TIP]
> **Upgrading from an older patched 1.4.0 build?** Just run `Install.bat` — it upgrades in place automatically while keeping your verified `aster-original-1.4.0.bak` backup. Run **`Restore.bat`** at any time to revert to stock Aster 1.4.0.

---

## Patch Stack

All 8 patches apply cleanly in sequence to upstream Aster `1.4.0` (`f452b5703689ad9f461e12cdbff5f66e0a17eb35`). Each file maps 1-to-1 to a single reviewable feature or fix:

| # | Patch | Scope |
| --- | --- | --- |
| 01 | [`01-module-selection.patch`](patches/01-module-selection.patch) | Reads optional module flags from `aster-patches-1.4.0.txt` |
| 02 | [`02-launchers-integration.patch`](patches/02-launchers-integration.patch) | Native **Hydra**, **Kryoto** (including saved shelves), and **Ascendara** (including Play Later) handoffs, multi-emulator achievements, Steam metadata/schema fallback, playtime sync, and read-only download progress with game title/art and on-disk completion detection |
| 03 | [`03-ally-game-bar.patch`](patches/03-ally-game-bar.patch) | **Xbox Game Bar** (`Win + G`) quick action on ROG Ally and ROG Xbox Ally |
| 04 | [`04-ally-hardware-controls.patch`](patches/04-ally-hardware-controls.patch) | Live ASUS `ATKACPI` controls (**Operating Mode**, **Power Limit TDP slider**, **80% Battery Care** toggle) and handheld-first Control Center default pins |
| 05 | [`05-ally-task-view-hold.patch`](patches/05-ally-task-view-hold.patch) | Dismisses Windows 11 25H2+ Task View on held Xbox button and keeps Aster's Task View focused |
| 06 | [`06-apps-launchers-row.patch`](patches/06-apps-launchers-row.patch) | Always-on **Launchers** shelf under Apps (Properties/Artwork/editing enabled, removal blocked) |
| 07 | [`07-steam-big-picture-guard.patch`](patches/07-steam-big-picture-guard.patch) | Exits background or minimized Steam Big Picture Mode via `steam://close/bigpicture` during gameplay |
| 08 | [`08-artwork-vertical-filter.patch`](patches/08-artwork-vertical-filter.patch) | Keeps square artworks (`512x512`, `1024x1024`, near-square) out of Vertical cover across all artwork providers |

---

## Repository Layout

```text
aster-patched/
├── patches/                  # Ordered 01-08 feature patches against Aster 1.4.0
├── installer/                # Install.bat, Restore.bat, Patch.bat, packaging & self-test
├── docs/guide.md             # Local build, verification, and rollback guide
├── Build.bat                 # Local Windows x64 build (PowerShell 5.1+ compatible)
└── .github/workflows/        # Automated Windows CI build workflow
```

---

<div align="center">

Based on **Aster** by [LoZazaMastro](https://github.com/LoZazaMastro/Aster)  
[Notice](NOTICE.md) · [License](LICENSE) · [Credits](THIRD_PARTY.md) · [Build & Rollback Guide](docs/guide.md)

</div>

# Aster Patched · 1.4.0

**Native launcher handoffs for Hydra, Kryoto and Ascendara on top of [Aster 1.4.0](https://github.com/LoZazaMastro/Aster/releases/tag/1.4.0).** Aster already reads these launchers' libraries; this patch makes their pages behave like Aster's built-in Steam integration.

> [!WARNING]
> **Unofficial and temporary. Expect patches to break with each Aster update.** Restore the original before updating. Never install an old 1.3.5 ZIP over 1.4.0.

## What it changes

- **Hydra / Kryoto / Ascendara libraries include uninstalled titles.** Hydra keeps its full local library. Kryoto's finished or stopped download history is shown beside installed games. Ascendara's cached downloads, download history and deleted-game stubs are resolved through its local index.
- **Install opens the game, not the launcher home.** Hydra is started with `--game shop:objectId --modal` (game page with download options); Kryoto with `kryoto://game/<slug>`; Ascendara with `ascendara://game/<gameID>`.
- **Uninstall opens that game's management page** in the same launcher.
- **Play stays native.** Installed Hydra/Kryoto/Ascendara games keep Aster's existing launch paths, achievements, playtime and running-game detection.
- **Automatic sync.** The library watcher rescans when the launcher writes its library/download records, so Install changes to Play when the game lands.
- **Missing launcher feedback.** If the launcher is not installed or its registered executable is gone, Aster says so instead of silently doing nothing.
- **Running Hydra workaround.** Hydra Neo 5.0.4 ignores `--game` on a second launch (it only forwards `hydralauncher://` links). When Hydra is already running, Aster closes it and relaunches it on the requested game page. Hydra may minimise to its tray on close, so Aster asks the window to close, then ends the remaining background process and starts it again. Active Hydra downloads may pause and resume from Hydra's own state.
- **Download helper removed.** No AsterHydra.exe, no custom download/extraction engine and no Go build dependency.

Optional patches remain selectable in the installer:

| Key | Patch | What it adds |
| --- | --- | --- |
| **1** | Xbox Game Bar | Pin **Win + G** under **Quick Settings → Performance** on ROG Ally and ROG Xbox Ally models. |
| **2** | Ally companion | Profile, power limits and battery readings in Quick Settings; opens Armoury Crate for adjustments. |

**A** selects both optional patches (`12`). The native launcher handoffs are always included.

## Install on Windows x64

1. [Download the source ZIP](https://github.com/ykyritsis/aster-patched/archive/refs/heads/main.zip), extract it and run **Build.bat** as a normal user. [Build requirements](docs/guide.md#build-on-your-windows-pc)
2. Quit Aster. Run **Install.bat** from the **generated package** as administrator.
3. Enter the numbers together, choose **A**, review the changes and type **YES**. Keep the package for **Restore.bat**.

Upgrading from an older patched build? Run its original **Restore.bat** before installing this package. If Aster already updated, leave the old backup alone. [Upgrade and rollback guide](docs/guide.md)

---

Based on Aster by LoZazaMastro, https://github.com/LoZazaMastro/Aster

[Notice](NOTICE.md) · [License](LICENSE) · [Credits](THIRD_PARTY.md) · [1.3.5 screenshot archive](docs/screenshots.md)

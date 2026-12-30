<h1 align="center">Aster Patched</h1>
<p align="center">Bring Hydra Neo, Kryoto, Ascendara and RecompLauncher into one Aster library.</p>

> [!WARNING]
> **Expect these patches to break with every Aster update.** They’re unofficial, temporary fixes for **Aster 1.3.5**. I plan to retire each patch when Aster adds the feature or supports it through plugins.
>
> Before updating Aster, close it and run **Restore.bat** from the package you installed as administrator. If Aster has already updated, leave the old backup alone.

<p align="center">
  <a href="https://github.com/ykyritsis/aster-patched/releases/download/1.3.5-patched-7.1/Aster-patched-1.3.5.zip"><img src="docs/download.svg" alt="Download Windows ZIP" width="296"></a><br>
  <sub>Windows x64 · Release 7.1 · Unsigned · <a href="https://github.com/ykyritsis/aster-patched/releases/tag/1.3.5-patched-7.1">Release notes and checksum</a></sub>
</p>

[![Aster’s Hydra Neo tab with a demo library of 17 games, including Hades II, Cyberpunk 2077 and Hollow Knight](docs/screens/hydra.webp)](docs/screenshots.md)

<p align="center"><sub>Hydra Neo in Aster’s demo mode · Sample library and progress · <a href="docs/screenshots.md">See all screenshots</a></sub></p>

## Install

1. Extract the Windows ZIP. Quit Aster and your launchers, including their tray icons.
2. Right-click **Install.bat** → **Run as administrator**. Choose **A** for all patches or enter numbers together. Review the changes and type **YES**.
3. Open Aster → **Settings → Library → Refresh library**.

| Key | Patch | What you get |
| :---: | --- | --- |
| 1 | Hydra Neo | Synced games, including uninstalled titles, and combined playtime |
| 2 | Kryoto | Local games, artwork and launcher links |
| 3 | Ascendara | Configured libraries, custom games and adjusted playtime |
| 4 | RecompLauncher | Installed recompilations, covers and launch support |
| 5 | Steam | Keep games hidden in Steam out of Aster |

**14** selects Hydra Neo and RecompLauncher. Run the same installer again to change your selection. Keep the extracted folder for **Restore.bat**.

All four integrations show achievement progress when the launcher saves it locally. Some games only have counts.

## Install Hydra games in Aster

**Source build only.** [Build on Windows](docs/guide.md#build-on-your-windows-pc) and select **1** or **A**. Open an uninstalled Hydra game, choose **Install**, then pick a source and folder. Aster handles supported direct HTTPS downloads and ZIP extraction. [Supported files and setup steps](docs/guide.md#hydra-downloads).

## Xbox Game Bar on Ally

[Build on Windows](docs/guide.md#build-on-your-windows-pc) and choose **6** or **A** in the generated installer. On ROG Ally and ROG Xbox Ally models, open **Quick Settings → Performance → Xbox Game Bar** to send **Win + G**. You can pin it for quicker access. Release 7.1 doesn't include this shortcut.

## Want automatic sync?

Release 7.1 uses manual refresh. **Automatic sync and live Hydra detection are in the source build only.** [Build on Windows](docs/guide.md#build-on-your-windows-pc) using **Build.bat**. The top-level Install.bat in the source ZIP downloads the published release.

---

[Installation and rollback](docs/guide.md) · [Screenshots](docs/screenshots.md) · [Official Aster](https://github.com/LoZazaMastro/Aster) · [Credits](THIRD_PARTY.md) · [License](LICENSE)

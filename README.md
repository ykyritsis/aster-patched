# Aster Patched

An unofficial Windows x64 build of [Aster 1.3.5](https://github.com/LoZazaMastro/Aster/releases/tag/1.3.5) with Hydra Neo, Kryoto, Ascendara and RecompLauncher in the library.

## Install

1. Install **Aster 1.3.5** in its default Program Files folder. Quit Aster and the game launchers, including their tray icons.
2. Open the [Windows builds](https://github.com/ykyritsis/aster-patched/actions/workflows/build.yml), select a successful run and download **Aster-patched-1.3.5** under Artifacts. GitHub requires sign-in. Extract the ZIP.
3. Right-click **Install.bat**, select **Run as administrator**, review the paths and hashes, then type **YES**.
4. Start Aster normally. Choose **Settings → Library → Refresh library**. Enable or disable each source there.

The ZIP from GitHub’s Code menu contains source templates only. You need the Windows artifact for installation.

## What the installer changes

The [batch scripts](installer) check the version, refuse an existing backup, check both packaged binaries against SHA-256 values filled at build time and wait for your consent. They copy the original executable and its hash to the Aster directory, install a patched aster.exe and add AsterLibraries.exe. The installer makes no network requests, does not stop processes, change security settings, register services or edit your library. The builds are unsigned. Bundled checksums detect mismatched files but do not establish publisher identity.

To undo, quit Aster and run **Restore.bat** from the same package as administrator. It checks the installed binaries and original backup before restoring. Restore before installing another patch or updating Aster. If an official update has already replaced the program, do not overwrite it with the old backup.

## Library sources

| Source | Library and launch | Progress |
| --- | --- | --- |
| Hydra Neo | Visible synced games including uninstalled titles. Launch through Hydra. | Combined Hydra, Steam and Epic playtime. Stored achievement counts. [Optional named list](hydra/README.md). |
| Kryoto Desktop | Local library, artwork and Kryoto library links. Hidden entries stay hidden. | Playtime and cached achievement definitions matched to available local or account ledger unlocks. |
| Ascendara | Configured libraries and custom games. Uses the Windows game handler when found, otherwise opens the game EXE directly. | Adjusted playtime and Achievement Watcher lists where present. Direct fallback bypasses handler features. |
| RecompLauncher | Installed recompilations with covers, titles and launch support. | The launcher handles its versions, setup and updates. |

The three new sources have their own logos, source filters and settings. Aster runs the read-only scanner on library refresh. Missing or locked stores can keep the previous snapshot. For Hydra, quit the tray app before refreshing. Manage installations, cloud accounts, updates and downloads in the original launchers. The reader does not scrape catalogue sites or sign in. A launcher can only report data present on this PC.

Steam’s hidden collection is respected by default. Re-show a game in Aster or turn off the Steam hidden-games option in Settings → Library. The collection no longer includes device-specific patches, the Home long-press workaround, the 1.2.0 installer or the old YouTube placeholder.

## Source

The [combined patch](patches/all-in-one.patch) targets [a25a29a](https://github.com/LoZazaMastro/Aster/commit/a25a29ad6805d742bb5235651ebdebfc8dd390c8). The [Windows workflow](.github/workflows/build.yml) documents the full build. The standard build omits the optional 32-bit in-game overlay compiler.

For a custom selection, use 01 for Steam visibility, 02 for RecompLauncher, then **one** 03 file. Use 03-launchers-after-recomp when including 02, or 03-launchers otherwise. The launcher patch requires the [Go reader](hydra/bridge) beside aster.exe. Use Git apply on a clean upstream checkout. The separate Hydra exporter targets Hydra itself.

[GPL-3.0-or-later](LICENSE) · [Launcher mark credits](THIRD_PARTY.md)

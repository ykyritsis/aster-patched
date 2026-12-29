# Aster Patched

An unofficial Windows x64 build of [Aster 1.3.5](https://github.com/LoZazaMastro/Aster/releases/tag/1.3.5) with Hydra Neo, Kryoto, Ascendara and RecompLauncher in the library.

**Automatic sync is in the source build.** [Download the source ZIP](https://github.com/ykyritsis/aster-patched/archive/refs/heads/main.zip), extract it and run **Build.bat** on Windows. The previous release (7.1) and the top-level Install.bat download do not include automatic sync.

## [Download Aster-patched-1.3.5.zip for Windows x64](https://github.com/ykyritsis/aster-patched/releases/latest/download/Aster-patched-1.3.5.zip)

1. Extract the whole ZIP. Quit Aster 1.3.5 and your launchers, including tray icons. If upgrading from an older patch, run **Restore.bat** from that old package as administrator first.
2. Right-click **Install.bat** → **Run as administrator**. Choose **A** for all or type numbers together, e.g. **14** for Hydra Neo and RecompLauncher. Review the files and type **YES**.
3. Open Aster → **Settings → Library → Refresh library**. Open a game and select its achievement count to see the available list.

| Key | Feature |
| --- | --- |
| 1 | Hydra Neo |
| 2 | Kryoto |
| 3 | Ascendara |
| 4 | RecompLauncher |
| 5 | Respect games hidden in Steam |

Run the same installer again to change your selection. All modules share one executable. The installer saves your choices in `aster-patches.txt` in the default Aster folder under Program Files. Launchers must also be enabled in Aster settings.

**Downloaded Code → Download ZIP?** Extract it and open the top-level **Install.bat** as a normal user. It asks before downloading the latest Windows release, verifies the ZIP using GitHub’s SHA-256 digest and opens the extracted folder. Then follow step 2. The Windows ZIP itself works offline.

## What the installer changes

The [batch scripts](installer) check the version, refuse an existing backup, check both packaged binaries against SHA-256 values filled at build time and wait for your consent. They copy the original executable and its hash to the Aster directory, install a patched aster.exe and add AsterLibraries.exe. The packaged installer makes no network requests, does not stop processes, change security settings, register services or edit your library. The builds are unsigned. Bundled checksums detect mismatched files but do not establish publisher identity.

To undo, quit Aster and run **Restore.bat** from the same package as administrator. It checks the installed binaries and original backup before restoring. Restore before installing another patch or updating Aster. If an official update has already replaced the program, do not overwrite it with the old backup.

## Library sources

| Source | Library and launch | Progress |
| --- | --- | --- |
| Hydra Neo | Visible synced games including uninstalled titles. Launch through Hydra. | Combined Hydra, Steam and Epic playtime. Stored counts and local Steam achievement lists when matching steam_settings definitions and Hydra Neo hook or GSE/Goldberg saves exist. [Optional named list](hydra/README.md). |
| Kryoto Desktop | Local library, artwork and Kryoto library links. Hidden entries stay hidden. | Playtime and cached achievement definitions matched to available local or account ledger unlocks and GSE/Goldberg saves, with cached icons and rarity. |
| Ascendara | Configured libraries and custom games. Uses the Windows game handler when found, otherwise opens the game EXE directly. | Adjusted playtime and Achievement Watcher lists where present. Direct fallback bypasses handler features. |
| RecompLauncher | Installed recompilations with covers, titles and launch support. | Reads cached lists, native definitions, progress and local or synced unlocks from achievements/store.json. |

### Automatic sync (source build)

While Aster is open, it watches enabled Hydra Neo, Kryoto, Ascendara and RecompLauncher data folders. It refreshes changed sources after 1.5 seconds of quiet, with an 8-second limit for continuous writes. A 90-second check catches missed events and newly created folders. The library, details page and control center use the updated achievement list. A launcher has to save changes to disk first.

Hydra can stay open. If its database is locked, the reader tries a read-only in-memory snapshot of up to 128 MiB. A busy or inaccessible database can delay updates. Aster keeps the previous library on a failed scan. If the snapshot is too large, quit Hydra once so the next scan can read the database directly.
 Manage installations, cloud accounts, updates and downloads in the original launchers. The reader does not scrape catalogue sites or sign in. A launcher can only report data present on this PC.

Steam’s hidden collection is respected by default. Re-show a game in Aster or turn off the Steam hidden-games option in Settings → Library. The collection no longer includes device-specific patches, the Home long-press workaround, the 1.2.0 installer or the old YouTube placeholder.

## Build on your Windows PC

Open **Build.bat** from the extracted source folder as a normal user. It needs PowerShell 7, Git, Node.js 24 with npm, Go 1.24.4 or newer, Rust stable x64 MSVC and Visual Studio Build Tools with Desktop development with C++ and a Windows SDK.

The script fetches the pinned Aster revision, applies the patches, runs tests and builds a Windows ZIP. It opens the output folder under `local-build`. Nothing is installed or published. Run **Install.bat** from the generated package to install.

The first compile can take a while. Subsequent builds reuse Cargo dependencies and the previous executable when the patch files and upstream version match. Edit the patch files in `patches`, not the generated checkout. To force a clean build, rename `local-build` before running the BAT again. Keep older packages for Restore.bat.

GitHub Actions runs only if started manually. A manual run on main publishes a release.

## Source

The [combined patch](patches/all-in-one.patch) targets [a25a29a](https://github.com/LoZazaMastro/Aster/commit/a25a29ad6805d742bb5235651ebdebfc8dd390c8). Apply [04](patches/04-achievements-and-selection.patch) after the combined patch for achievement support and module selection, followed by [05](patches/05-imported-sync.patch) for automatic syncing. The [Windows workflow](.github/workflows/build.yml) documents the full build. The standard build omits the optional 32-bit in-game overlay compiler.

For older source-only combinations without 04, use 01 for Steam visibility, 02 for RecompLauncher, then **one** 03 file. Use 03-launchers-after-recomp when including 02, or 03-launchers otherwise. The launcher patch requires the [Go reader](hydra/bridge) beside aster.exe. Use Git apply on a clean upstream checkout. The separate Hydra exporter targets Hydra itself.

[GPL-3.0-or-later](LICENSE) · [Launcher mark credits](THIRD_PARTY.md)

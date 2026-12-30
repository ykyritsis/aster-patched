# Aster Patched guide

[Back to the download and installation steps](../README.md)

## Installing and changing patches

Use [Aster 1.3.5](https://github.com/LoZazaMastro/Aster/releases/tag/1.3.5) in its default Program Files folder. Follow the [installation steps](../README.md#install). If you're replacing an older patch, run its **Restore.bat** as administrator first. Make sure the launchers you chose are enabled in Aster’s library settings.

If you used **Code → Download ZIP**, the top-level **Install.bat** asks before downloading the latest Windows release. Run it as a normal user. It checks the ZIP against GitHub’s SHA-256 digest and opens the extracted folder. Run the packaged **Install.bat** as administrator from there.

## What the installer changes

The [batch scripts](../installer) check the version, refuse an existing backup, check both packaged binaries against SHA-256 values filled at build time and wait for your consent. They copy the original executable and its hash to the Aster directory, install a patched aster.exe and add AsterLibraries.exe. The packaged installer makes no network requests, does not stop processes, change security settings, register services or edit your library. The builds are unsigned. Bundled checksums detect mismatched files but do not establish publisher identity.

To undo, quit Aster and run **Restore.bat** from the same package as administrator. It checks the installed binaries and original backup before restoring. Restore before installing another patch or updating Aster. If an official update has already replaced the program, do not overwrite it with the old backup.

## Library sources

| Source | Library and launch | Progress |
| --- | --- | --- |
| Hydra Neo | Visible synced games including uninstalled titles. Launch through Hydra or run a game linked in Aster directly. | Combined Hydra, Steam and Epic playtime. Stored counts and local Steam achievement lists when matching steam_settings definitions and Hydra Neo hook or GSE/Goldberg saves exist. [Optional named list](../hydra/README.md). |
| Kryoto Desktop | Local library, artwork and Kryoto library links. Hidden entries stay hidden. | Playtime and cached achievement definitions matched to available local or account ledger unlocks and GSE/Goldberg saves, with cached icons and rarity. |
| Ascendara | Configured libraries and custom games. Uses the Windows game handler when found, otherwise opens the game EXE directly. | Adjusted playtime and Achievement Watcher lists where present. Direct fallback bypasses handler features. |
| RecompLauncher | Installed recompilations with covers, titles and launch support. | Reads cached lists, native definitions, progress and local or synced unlocks from achievements/store.json. |

### Automatic sync (source build)

While Aster is open, it watches enabled Hydra Neo, Kryoto, Ascendara and RecompLauncher data folders. It refreshes changed sources after 1.5 seconds of quiet, with an 8-second limit for continuous writes. A 90-second check catches missed events and newly created folders. The library, details page and control center use the updated achievement list. A launcher has to save changes to disk first.

Hydra can stay open. If its database is locked, the reader tries a read-only in-memory snapshot of up to 128 MiB. A busy or inaccessible database can delay updates. Aster keeps the previous library on a failed scan. If the snapshot is too large, quit Hydra once so the next scan can read the database directly.
Manage cloud accounts, updates and unsupported downloads in the original launchers. The reader does not scrape catalogue sites or sign in. A launcher can only report data present on this PC.

Steam’s hidden collection is respected by default. Re-show a game in Aster or turn off the Steam hidden-games option in Settings → Library.

## Hydra downloads

The source build adds installation to option **1**. Release 7.1 only imports the library. This feature targets Hydra 5.0.4's local index format. No Hydra patch, plugin, additional service or account login is required.

1. Refresh your configured sources in Hydra. In Aster open an uninstalled Hydra title and select **Install**.
2. Choose a source and a local destination. Review the host, title and size. Only use trusted files you have permission to download. Published sizes are estimates. Leave room for both download and extraction.
3. Use Aster's activity list or the game page to manage the queue. Transfers run one at a time. Paused downloads can continue from the last byte when the host supports ranges and provides a matching strong ETag. Other transfers restart. Reopen Aster and resume interrupted jobs manually.
4. Select **Finish installation**. For a portable ZIP, select the game EXE. For an installer, choose **Open download folder**, review and run setup yourself, then select the installed game's EXE. Aster refreshes the library and launches your selection directly on **Play**. Removing a finished item from the queue keeps the files.

**Supported** · Single-file HTTPS downloads on port 443, including public PixelDrain file links and direct archive.org files. Aster extracts ordinary unencrypted ZIPs and saves Windows executable downloads as setup.exe. The maximum download and expanded size are each 256 GiB. A link that returns a web page or needs authentication will fail.

**Use Hydra** for torrents, multipart or encrypted archives, service-specific hosters, account downloads and other formats. Only exact shop and game ID matches from local indexes are listed. Some Epic catalogue aliases may be missing. Aster does not add, remove or refresh sources in Hydra.

**Storage** · Aster uses the existing AsterLibraries helper on demand. The helper reads Hydra's library and matched source indexes locally. Only starting a transfer contacts the file host. No download URLs are stored in Aster's queue. Per-game records are in `%LOCALAPPDATA%\Aster\HydraInstalls`. Aster does not update Hydra's queue, registered installs, playtime or achievements. Direct launches bypass Hydra features. Restore.bat leaves downloaded games and per-user records in place.

## Build on your Windows PC

[Download the source ZIP](https://github.com/ykyritsis/aster-patched/archive/refs/heads/main.zip). Open **Build.bat** from the extracted source folder as a normal user. It needs PowerShell 7, Git, Node.js 24 with npm, Go 1.24.4 or newer, Rust stable x64 MSVC and Visual Studio Build Tools with Desktop development with C++ and a Windows SDK.

The script fetches the pinned Aster revision, applies the patches, runs tests and builds a Windows ZIP. It opens the output folder under `local-build`. Nothing is installed or published. Run **Install.bat** from the generated package to install.

For **Xbox Game Bar**, select **6** on its own, combine it with other numbers, or choose **A** for all. On supported ROG Ally and ROG Xbox Ally models, select **Quick Settings → Performance → Xbox Game Bar**. Aster closes the panel before sending **Win + G**. The shortcut requires Windows Game Bar to be installed and enabled.

The first compile can take a while. Subsequent builds reuse Cargo dependencies and the previous executable when the patch files and upstream version match. Edit the patch files in `patches`, not the generated checkout. To force a clean build, rename `local-build` before running the BAT again. Keep older packages for Restore.bat.

GitHub Actions runs only if started manually. A manual run on main publishes a release.

## Source

The [combined patch](../patches/all-in-one.patch) targets [a25a29a](https://github.com/LoZazaMastro/Aster/commit/a25a29ad6805d742bb5235651ebdebfc8dd390c8). Apply [04](../patches/04-achievements-and-selection.patch) after the combined patch for achievement support and module selection, followed by [05](../patches/05-imported-sync.patch) for automatic syncing and [06](../patches/06-ally-game-bar.patch) for the Ally Game Bar shortcut. Apply [07](../patches/07-hydra-install.patch) last and build the matching helper from hydra/bridge. The [Windows workflow](../.github/workflows/build.yml) documents the full build. The standard build omits the optional 32-bit in-game overlay compiler.

For older source-only combinations without 04, use 01 for Steam visibility, 02 for RecompLauncher, then **one** 03 file. Use 03-launchers-after-recomp when including 02, or 03-launchers otherwise. The launcher patch requires the [Go reader](../hydra/bridge) beside aster.exe. Use Git apply on a clean upstream checkout. The separate Hydra exporter targets Hydra itself.

[GPL-3.0-or-later](../LICENSE) · [Launcher mark credits](../THIRD_PARTY.md)

# Aster Patched for 1.4.0

[Back to the patch list](../README.md)

## Upgrading

Install [official Aster 1.4.0](https://github.com/LoZazaMastro/Aster/releases/tag/1.4.0) first if you are coming from Aster 1.3.5. Quit Aster and run the **Restore.bat** from your old patch package before updating. Never copy a 1.3.5 executable over 1.4.0.

## Launcher handoffs (always included)

Enable Hydra, Kryoto and/or Ascendara in **Aster → Settings → Library**. Aster reads each launcher's local files; no account password, token or download URL is read by this patch.

### What you see

| Launcher | Installed games | Uninstalled titles shown | Install / Open page | Uninstall |
| --- | --- | --- | --- | --- |
| **Hydra (Neo)** | From `hydra-db` LevelDB | All non-deleted, non-concealed local library games, including ones with no executable yet | `Hydra Neo.exe --game <shop>:<objectId> --modal` | `--game <shop>:<objectId>` |
| **Kryoto Desktop** | From `library.json` | Finished, failed, paused or cancelled records in `downloads.json`, matched by Kryoto's page slug | `kryoto://game/<slug>` | `kryoto://game/<slug>` |
| **Ascendara** | From `.ascendara.json` game folders | `downloadCache/*.json`, `timestamp.ascendara.json → downloadedHistory`, and `_isDeleted` stubs in `games.json`; game IDs come from the record or Ascendara's local index | `ascendara://game/<gameID>` | `ascendara://game/<gameID>` |

Notes:

- Hydra titles already in the local LevelDB library were visible before this patch; they now open their own page on Install instead of Hydra's home screen.
- Kryoto history is not a full store catalogue. Titles are only listed if Kryoto wrote a download record for them and the record has a valid page slug.
- Ascendara cloud-only library entries are not read: they live only on Ascendara's online account. Local history/cache entries and installed folders are shown. Ascendara treats games without a local cache record as searchable catalogue items, not library ownership.
- The launchers' own pages remain the source of truth for downloading, updating, repairing and removing games. Aster never downloads or extracts files for them.

### Installation detection

Aster's existing library watcher already watches:

- Hydra's `hydra-db` folder (plus achievement/emulator save folders);
- Kryoto's data folder (`library.json`, `achievements`, settings and saves);
- Ascendara's configured game folders, its data folder and `downloadCache`.

After you press **Install** and complete the installation in the launcher, the watcher rescans that library and the card changes from **Install** to **Play**. Pressing **Play** runs the launcher's normal game process (Hydra/Kryoto URI or Ascendara's game handler), so playtime and achievements continue to sync.

### Running Hydra

Hydra Neo 5.0.4's single-instance listener only handles `hydralauncher://` links and `--big-picture`; it discards `--game`, `--path` and `--modal` when another copy is already running (including in the tray). Aster therefore:

1. launches Hydra directly with `--game <shop>:<objectId> [--modal]` when Hydra is not running;
2. when Hydra is running, asks its visible windows to close (saving bounds), then ends any remaining background Hydra process and relaunches with the requested arguments.

This is a workaround for the upstream Hydra limitation. An active Hydra download may pause and resume in Hydra after the restart. If Hydra is running a game, finish it before asking Aster to open another Hydra page. Kryoto and Ascendara accept links while already running, so they are not restarted.

### Missing launcher or bad launcher data

- If the registered launcher executable is missing or no longer exists, Aster reports that the launcher needs to be installed or repaired instead of opening nothing.
- If a title has no usable page key (for example a hand-added custom game), Aster falls back to opening the launcher's home screen.
- Errors from the handoff are shown as Aster toasts/messages using the store name (Hydra, Kryoto or Ascendara).

### Verification on this PC

Validation targets the real launcher files on Windows:

- `Hydra Neo.exe --game steam:224060` cold-started directly on Hydra's **Deadpool** page.
- `kryoto://game/<slug>` is Kryoto Desktop's own documented game-page link.
- `ascendara://game/<gameID>` is Ascendara's own protocol handler; it navigates the renderer to `/download` with that game.
- The patch repo builds without Go and without the old `AsterHydra.exe` helper.

## Install and rollback

Build the Windows package below. Quit Aster, including its tray icon. In the generated package run **Install.bat** as administrator. Enter **1** for Xbox Game Bar, **2** for Ally companion, **12**/A for both, or press Enter to cancel. Review the paths and hash, then type **YES**.

The installer checks Aster 1.4.0's version and the package hash before copying anything. It backs up `aster.exe` and its hash, replaces `aster.exe` and adds `aster-patches-1.4.0.txt` in `Program Files\Aster`. The installer does not stop processes, register services or change Windows security settings. The package is unsigned. Checksums detect file changes but cannot authenticate a publisher.

Keep the generated package. Quit Aster and run its **Restore.bat** as administrator before the next update. It checks the installed file and backup before restoring the original. If an official update has already replaced the program, do not overwrite it with an old backup.

## Ally companion

Before switching, return any existing Aster power override to Automatic. With **2** selected on a supported Ally, open **Quick Settings → Performance**. The Armoury Crate tile shows the reported profile and sustained wattage. Select it to open the detected ASUS app. Select the power or battery tile to refresh readings. Some firmware omits limits and Windows may omit the battery estimate.

Armoury Crate keeps control of TDP, fans and charging. This option suppresses Aster's handheld power and charge overrides. It leaves ASUS services and the existing Windows power controls alone.

## Xbox Game Bar

With **1** selected on supported ROG Ally and ROG Xbox Ally models, select **Quick Settings → Performance → Xbox Game Bar**. Aster closes the panel before sending **Win + G**. The shortcut requires Windows Game Bar to be installed and enabled.

## Build on your Windows PC

[Download the source ZIP](https://github.com/ykyritsis/aster-patched/archive/refs/heads/main.zip). Open **Build.bat** from the extracted source folder as a normal user. It needs PowerShell 7, Git, Node.js 24 with npm, Rust stable x64 MSVC and Visual Studio Build Tools with Desktop development with C++ and a Windows SDK. **Go is no longer needed.**

The script fetches the pinned Aster revision, applies the patches, runs tests and builds a Windows ZIP. It opens the output folder under `local-build`. Nothing is installed or published. Run **Install.bat** from the generated package to install.

The first compile can take a while. Subsequent builds reuse Cargo dependencies and the previous executable when the patch files and upstream version match. Edit the patch files in `patches`, not the generated checkout. To force a clean build, rename `local-build` before running the BAT again. Keep older packages for Restore.bat.

GitHub Actions runs only if started manually. A manual run on main publishes a release.

## Source

The build pins [Aster 1.4.0](https://github.com/LoZazaMastro/Aster/commit/f452b5703689ad9f461e12cdbff5f66e0a17eb35). It applies [selection](../patches/00-selection.patch), [Game Bar](../patches/06-ally-game-bar.patch), [native launcher handoffs](../patches/07-launcher-handoff.patch) and [Ally companion](../patches/08-ally-companion.patch) in order.

[License](../LICENSE) · [Aster notice](../NOTICE.md) · [Credits](../THIRD_PARTY.md)

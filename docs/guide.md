# Aster Patched for 1.4.0

[Back to the patch list](../README.md)

## Upgrading

If you only used the launcher libraries, achievements, automatic sync or Steam hidden games, install [official Aster 1.4.0](https://github.com/LoZazaMastro/Aster/releases/tag/1.4.0). Those features now ship with Aster.

Before updating a patched 1.3.5 installation, quit Aster and use **Restore.bat** from that same package. If you already updated, leave the old backup alone. Never copy a 1.3.5 executable over 1.4.0.

## Installation and rollback

Build the Windows package below. Quit Aster, including its tray icon. In the generated package run **Install.bat** as administrator. Enter **134** for all three download integrations, **5** for Ally companion, **2** for Game Bar or **A** for everything. Combine numbers without spaces. Review the paths and hashes, then type **YES**. Run the same installer again to change your selection.

The installer checks Aster’s version and the two package hashes before copying anything. It backs up aster.exe and its hash, replaces aster.exe and adds AsterHydra.exe and aster-patches-1.4.0.txt in Program Files\Aster. The helper runs on demand for the selected download integrations. The installer does not stop processes, register services or change Windows security settings. The package is unsigned. Checksums detect file changes but cannot authenticate a publisher.

Keep the generated package. Quit Aster and run its **Restore.bat** as administrator before the next update. It checks the installed files and backup before restoring the original. If an official update has already replaced the program, do not overwrite it with an old backup.

## Ally companion

Before switching, return any existing Aster power override to Automatic. With **5** selected on a supported Ally, open **Quick Settings → Performance**. The Armoury Crate tile shows the reported profile and sustained wattage. Select it to open the detected ASUS app. Select the power or battery tile to refresh readings. Some firmware omits limits and Windows may omit the battery estimate.

Armoury Crate keeps control of TDP, fans and charging. This option suppresses Aster’s handheld power and charge overrides. It leaves ASUS services and the existing Windows power controls alone.

## Hydra downloads

Enable each selected launcher in Aster’s library settings. The queue works with three local sources.

- **1 Hydra** reads the Hydra 5.0.4 local download indexes. Refresh configured sources in Hydra first.
- **3 Ascendara** matches single-file downloadCache records by game folder.
- **4 Kryoto** matches downloads.json records by game ID or library slug and checks SHA-256 when supplied.

These are local records, not complete store catalogues. Links can expire. If needed, supply a trusted direct HTTPS link for the game. Pasted links stay in memory. After restarting Aster you may need to cancel and re-add a manual transfer.

1. In Aster open an uninstalled title from a selected launcher and select **Install**.
2. Choose a source and a local destination. Review the host, title and size. Only use trusted files you have permission to download. Published sizes are estimates. Leave room for both download and extraction.
3. Use Aster's activity list or the game page to manage the queue. Transfers run one at a time. Paused downloads can continue from the last byte when the host supports ranges and provides a matching strong ETag. Other transfers restart. Reopen Aster and resume interrupted jobs manually.
4. Select **Finish installation**. For a portable ZIP, select the game EXE. For an installer, choose **Open download folder**, review and run setup yourself, then select the installed game's EXE. Aster refreshes the library and launches your selection directly on **Play**. Removing a finished item from the queue keeps the files.

**Supported** · Single-file HTTPS downloads on port 443, including public PixelDrain file links and direct archive.org files. Aster extracts ordinary unencrypted ZIPs and saves Windows executable downloads as setup.exe. The maximum download and expanded size are each 256 GiB. A link that returns a web page or needs authentication will fail.

**Use the original launcher** for torrents, multipart or encrypted archives, service-specific hosters, account downloads and other formats. For Hydra, only exact shop and game ID matches from local indexes are listed. Some Epic catalogue aliases may be missing. Aster does not add, remove or refresh sources in Hydra.

**Storage** · Aster reads Hydra’s library and source IDs locally. AsterHydra reads the matching download indexes. Only starting a transfer contacts the file host. No download URLs are stored in Aster's queue. Per-game records are in `%LOCALAPPDATA%\Aster\HydraInstalls`. Aster keeps its own queue and install records. Launching directly may bypass launcher playtime and achievements. Restore.bat leaves downloaded games and per-user records in place.

## Build on your Windows PC

[Download the source ZIP](https://github.com/ykyritsis/aster-patched/archive/refs/heads/main.zip). Open **Build.bat** from the extracted source folder as a normal user. It needs PowerShell 7, Git, Node.js 24 with npm, Go 1.24.4 or newer, Rust stable x64 MSVC and Visual Studio Build Tools with Desktop development with C++ and a Windows SDK.

The script fetches the pinned Aster revision, applies the patches, runs tests and builds a Windows ZIP. It opens the output folder under `local-build`. Nothing is installed or published. Run **Install.bat** from the generated package to install.

For **Xbox Game Bar**, select **2** on its own, combine it with other numbers, or choose **A** for all. On supported ROG Ally and ROG Xbox Ally models, select **Quick Settings → Performance → Xbox Game Bar**. Aster closes the panel before sending **Win + G**. The shortcut requires Windows Game Bar to be installed and enabled.

The first compile can take a while. Subsequent builds reuse Cargo dependencies and the previous executable when the patch files and upstream version match. Edit the patch files in `patches`, not the generated checkout. To force a clean build, rename `local-build` before running the BAT again. Keep older packages for Restore.bat.

GitHub Actions runs only if started manually. A manual run on main publishes a release.

## Source

The build pins [Aster 1.4.0](https://github.com/LoZazaMastro/Aster/commit/f452b5703689ad9f461e12cdbff5f66e0a17eb35). It applies [selection](../patches/00-selection.patch), [Game Bar](../patches/06-ally-game-bar.patch), [launcher downloads](../patches/07-hydra-install.patch) and [Ally companion](../patches/08-ally-companion.patch) in order and builds the [download helper](../hydra/bridge). The optional [Hydra achievement exporter](../hydra/README.md) is separate and never installed by these scripts.

[License](../LICENSE) · [Aster notice](../NOTICE.md) · [Credits](../THIRD_PARTY.md)

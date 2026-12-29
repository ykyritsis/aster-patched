# Hydra Neo library import

Use the installed Windows version of Hydra Neo (Hydra 5) and Aster 1.3.5. The importer reads your local library after Hydra has synced it. It never requests a login or writes game records to Hydra.

1. Launch both apps once. Let Hydra finish syncing your library. Quit both apps, including their tray icons.
2. Run **AsterHydra.exe** as your normal Windows user. Select **1**. Check the detected Hydra link handler, titles and counts. Type **YES** to save or press Enter to cancel.
3. Open **Settings → Library → Refresh library** in Aster. Include uninstalled games in the library filter.
4. Repeat after changing installations or playing games. This is a manual, one-way import. Install games through Hydra.

| Feature | Stock Aster | With Aster patch 04 |
| --- | --- | --- |
| Visible games including uninstalled titles | Custom games with a status tag | Native installed flag and library filter |
| Playtime | Aster minutes and Hydra tag | Aster minutes and Hydra tag |
| Achievement totals when available | Cover tag | Cover tag and details when both counts are known |
| Named achievements and unlock dates | Unavailable | Requires the optional Hydra exporter below |

Stock Aster treats every custom entry as installed. Only use Play for titles marked installed. The Aster patch also blocks launching an uninstalled entry. Use the patched build consistently, since stock Aster drops extra snapshot fields on save. Reimport after switching builds.

## How refresh works

- Reads the games sublevel of `%APPDATA%\hydralauncher-native\hydra-db` or the profile set by `HYDRA_USER_DATA`. Hidden, deleted and malformed records are skipped. Only an existing local Windows EXE counts as installed. Managed games and emulated games without a local EXE can appear uninstalled.
- Uses a stable ID derived from the Hydra launch link. A matching custom executable or existing link is skipped. Other store copies may appear separately. The title and personal notes are retained. The importer reserves tags beginning with “Hydra · Installed · ” and “Hydra · Not installed · ”.
- Adds Hydra, Steam and Epic milliseconds as Hydra does, then keeps the larger of that duration in whole minutes and Aster’s tracked minutes. It never adds the same snapshot twice. Achievement counts come from the local game record. Missing totals remain unknown.
- The importer saves a private backup next to `%LOCALAPPDATA%\Aster\Data\user.json` before replacing it. Keep these files private. Option **2** removes matching imports and leaves play history. A hidden or deleted title imported earlier remains until removed. For a full rollback, exit Aster and copy the relevant `user-before-hydra-*.bak` over user.json. This also reverts other changes made since that backup.

## Optional named achievements

Hydra keeps achievement definitions and individual unlocks in memory. To export those, build a separate copy of [Hydra at a8a6676](https://github.com/hydralauncher/hydra/tree/a8a66769c04146477cacfb06bc83c79cb8e47403) with the patch below. Follow [Hydra’s development instructions](https://github.com/hydralauncher/hydra/blob/a8a66769c04146477cacfb06bc83c79cb8e47403/docs/development.md).

```powershell
git clone https://github.com/hydralauncher/hydra.git
cd hydra
git checkout a8a66769c04146477cacfb06bc83c79cb8e47403
git apply --check ../aster-patched/hydra/export-achievements.patch
git apply ../aster-patched/hydra/export-achievements.patch
```

Sign in and open a game’s achievements in that build. On a fresh successful list load it writes local JSON under the Hydra profile’s AsterAchievements folder. The export includes your Hydra user ID, achievement names, descriptions, unlock states and timestamps. Locked secrets stay masked. Close Hydra and run the importer again. Only lists matching the current account are read. A list with fewer achievements or unlocks than the stored counts falls back to the summary. There is no background refresh. Remove local exports if you no longer want them, and reimport. Remove old imports before changing accounts.

## Build the importer

From this folder, with Go 1.24.4 or newer on Windows x64, run

```powershell
cd bridge
go test ./...
go build -trimpath -buildvcs=false -o ../AsterHydra.exe .
```

Source and tests are in [bridge](bridge). Third-party notices are in [licenses](licenses).

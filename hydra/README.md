# Local library reader

Aster calls AsterLibraries.exe with --scan and one source name. Scans print JSON and never update launcher records. No manual import or administrator privileges are required while playing.

The original standalone importer is still available by opening the helper without arguments. It modifies user.json only after confirmation and creates a backup. Use it only for stock Aster. If you previously imported custom Hydra games, the native source takes priority over entries with the same ID. Option 2 removes legacy imports while both launchers are closed.

## Aster-managed installs

Patch 07 uses the same helper with `--hydra-install`. It reads a single request from Aster over stdin, sends progress over stdout, and exits after the operation. Scanning remains read-only. Downloads and local program selections are separate from Hydra. See [Hydra downloads](../docs/guide.md#hydra-downloads).

## Optional named achievements

When local Steam definitions and matching saves are unavailable, Hydra may keep the complete list only in memory. To export those, build a separate copy of [Hydra at a8a6676](https://github.com/hydralauncher/hydra/tree/a8a66769c04146477cacfb06bc83c79cb8e47403) with the patch below. Follow [Hydra’s development instructions](https://github.com/hydralauncher/hydra/blob/a8a66769c04146477cacfb06bc83c79cb8e47403/docs/development.md).

```powershell
git clone https://github.com/hydralauncher/hydra.git
cd hydra
git checkout a8a66769c04146477cacfb06bc83c79cb8e47403
git apply --check ../aster-patched/hydra/export-achievements.patch
git apply ../aster-patched/hydra/export-achievements.patch
```

Sign in and open a game’s achievements in that build. On a fresh successful list load it writes local JSON under the Hydra profile’s AsterAchievements folder. The export includes your Hydra user ID, achievement names, descriptions, unlock states and timestamps. Locked secrets stay masked. The sync patch watches the export folder. Only lists matching the current account are read. A list with fewer achievements or unlocks than the stored counts falls back to the summary. Aster cannot force Hydra to generate a new export. Remove local exports if you no longer want them, and refresh. Refresh the library after switching accounts.


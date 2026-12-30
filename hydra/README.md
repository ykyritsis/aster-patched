# Launcher downloads

The [Aster 1.4.0 patch](../patches/07-hydra-install.patch) uses Aster’s own library and LevelDB reader. The bundled AsterHydra helper reads Hydra indexes, Ascendara cached links and Kryoto download history for enabled integrations and handles transfers on demand. It exits after each operation. [Supported files and installation](../docs/guide.md#hydra-downloads).

## Optional named achievements

When local Steam definitions and matching saves are unavailable, Hydra may keep the complete list only in memory. To export those, build a separate copy of [Hydra at a8a6676](https://github.com/hydralauncher/hydra/tree/a8a66769c04146477cacfb06bc83c79cb8e47403) with the patch below. Follow [Hydra’s development instructions](https://github.com/hydralauncher/hydra/blob/a8a66769c04146477cacfb06bc83c79cb8e47403/docs/development.md).

```powershell
git clone https://github.com/hydralauncher/hydra.git
cd hydra
git checkout a8a66769c04146477cacfb06bc83c79cb8e47403
git apply --check ../aster-patched/hydra/export-achievements.patch
git apply ../aster-patched/hydra/export-achievements.patch
```

Sign in and open a game’s achievements in that build. On a fresh successful list load it writes local JSON under the Hydra profile’s AsterAchievements folder. The export includes your Hydra user ID, achievement names, descriptions, unlock states and timestamps. Locked secrets stay masked. Option 1 reads matching exports alongside Aster’s built-in achievement data. Refresh the library after the first export. Only lists matching the current account are read. A list with fewer achievements or unlocks than the stored counts falls back to the summary. Aster cannot force Hydra to generate a new export. Remove local exports if you no longer want them, and refresh. Refresh the library after switching accounts.


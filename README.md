# Aster Patched

Four optional Windows patches for [Aster 1.3.5](https://github.com/LoZazaMastro/Aster/releases/tag/1.3.5). This is an unofficial community project.

| Patch | What changes |
| --- | --- |
| [Hydra Neo](patches/04-hydra-neo.patch) | Shows installed and uninstalled games, playtime and achievement progress from the [local importer](hydra/README.md). Installed games open through Hydra. |
| [Steam hidden games](patches/01-steam-hidden-games.patch) | Respects Steam’s hidden collection. You can show a game again in Aster or disable this in Settings → Library. |
| [RecompLauncher](patches/02-recomplauncher.patch) | Adds installed recompilations to the library and launches them with RecompLauncher. Manage versions and mods there. |
| [Task View](patches/03-task-view.patch) | Dismisses Windows Task View when holding Home opens Aster’s window manager. Skip this patch if the two views never overlap. |

## Get the Windows build

Open **Actions → Build Windows → Run workflow** on a fork or a repository where you have write access. A successful run produces two downloadable artifacts.

- **AsterHydra-x64** contains the standalone importer. It also works with stock Aster, with [display limitations](hydra/README.md).
- **Aster-patched-1.3.5** contains the patched launcher executable. It requires the official 1.3.5 installation and its resources. The standard Windows build here omits the optional 32-bit in-game overlay compiler.

These builds are unsigned. For a successful launcher build, exit Aster fully, keep a copy of the original executable outside its folder, then replace only the matching 1.3.5 executable. To undo, close Aster and restore the matching original. An upstream update may replace the patched file. Never put this build over another version.

## Build locally

Use Windows x64 with Git, Node.js 24, Rust stable MSVC, Visual Studio C++ build tools and the Windows SDK. From the directory containing this checkout, run the following in PowerShell.

```powershell
git clone --branch 1.3.5 --depth 1 https://github.com/LoZazaMastro/Aster.git Aster
cd Aster
git apply --check ../aster-patched/patches/all-in-one.patch
git apply ../aster-patched/patches/all-in-one.patch
npm ci
npm run build
$env:TAURI_CONFIG = '{"bundle":{"resources":[]}}'
cargo build --locked --release --manifest-path src-tauri/Cargo.toml --features tauri/custom-protocol
Remove-Item Env:TAURI_CONFIG
```

For a smaller build, replace the two all-in-one commands with the same commands for your chosen numbered files in ascending order. Use either the individual patches or the combined file. The [Hydra achievement exporter](hydra/export-achievements.patch) targets a different repository.

## Version notes

The base is [a25a29a](https://github.com/LoZazaMastro/Aster/commit/a25a29ad6805d742bb5235651ebdebfc8dd390c8). The 1.3.5 refresh drops the device-specific controls and repair utility, the 1.2.0 binary and its version-locked scripts. Aster now ships its own YouTube proof script. Leave that file intact.

The Steam and RecompLauncher patches now use the updated library scan and launcher window handling. The Task View workaround remains optional.

All 15 nonempty patch combinations applied against the pinned source in numeric order. The combined tree matched the all-in-one patch. TypeScript and Vite passed. The importer passed synthetic library tests and cross-compiled for Windows x64. Native Windows builds and live game sessions still need verification.

[GPL-3.0-or-later](LICENSE) · [Upstream Aster](https://github.com/LoZazaMastro/Aster) · [Hydra](https://github.com/hydralauncher/hydra)

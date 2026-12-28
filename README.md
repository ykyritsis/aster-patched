# aster-patched

My patched build of [Aster](https://github.com/LoZazaMastro/Aster) 1.2.0, for the Ally and the PC. Unofficial.

## Install

1. Install [Aster](https://github.com/LoZazaMastro/Aster/releases) 1.2.0 and open it once.
2. Download `aster-1.2.0-patched.zip` from this repo's Releases and extract it.
3. Run `install.cmd`, allow it, and quit Aster if it's open.

`install.cmd` finds Aster's folder, checks both files and keeps the original as `aster-original.exe`.
`restore-original.cmd` puts it back. An official Aster update replaces the patched one, and this build shouldn't go over a newer version.

## What's in it

| Change | On a PC | Turn it off |
|---|---|---|
| Games hidden in Steam stay hidden | Yes | Settings > Library > Hide games hidden in Steam |
| RecompLauncher games in the library | Yes, if it's installed | Settings > Library > RecompLauncher |
| Home held: Task View no longer covers Aster | Yes | No switch |
| Command Center and Armoury Crate buttons | Does nothing | ROG Ally only |
| Ally's own controls shown as built in | Does nothing | ROG Ally only |

`ally-repair.cmd` is optional and only for a ROG Ally. It asks before each step: stop Xbox mode starting by itself, and turn Armoury Crate's services back on after Scarlett.

## Build it with only some of them

`patches/` has each change by itself, made for upstream commit `bc729b4`. Apply the ones you want, in any order:

```
git clone https://github.com/LoZazaMastro/Aster && cd Aster
git checkout bc729b4
git am --3way ../aster-patched/patches/1-steam-hidden-games.patch
```

`all-in-one.patch` has everything (`git apply`). It also adds an empty `src-tauri/src/youtube_proof.js`, which upstream removed but still needs to build. With single patches, create that file yourself.

GPL-3.0-or-later, like Aster.

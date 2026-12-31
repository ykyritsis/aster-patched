# Build, Test, and Rollback Guide

## Installing a Prebuilt Release

1. Download `Aster-patched-1.4.0.zip` from **Releases -> Assets** (not "Source code").
2. Extract all files and quit Aster.
3. Double-click `Install.bat` (auto-elevates via UAC, zero prompts, works on built-in Windows PowerShell 5.1).
4. Open Aster normally.

In-place upgrades from an older patched 1.4.0 build are automatic and preserve your original `aster-original-1.4.0.bak` backup. ROG Ally / ROG Xbox Ally controls activate automatically on ASUS handheld hardware only.

## Rolling Back to Stock Aster 1.4.0

1. Quit Aster.
2. Double-click `Restore.bat` from the extracted release folder.
3. `Restore.bat` verifies the SHA-256 of `aster-original-1.4.0.bak`, restores `aster.exe`, and removes the backup files.

Always restore stock Aster before installing an official Aster update.

## Building Locally on Windows x64

Requirements:
- Git
- Node.js 24+
- Rust 1.100+ (`x86_64-pc-windows-msvc` toolchain)
- Built-in Windows PowerShell 5.1 (PowerShell 7 is optional)

Run `Build.bat` from the repository root. It fetches upstream Aster `1.4.0` (`f452b5703689ad9f461e12cdbff5f66e0a17eb35`), applies `patches/aster-patched-1.4.0.patch`, runs the frontend test suite, builds `aster.exe`, and outputs `Aster-patched-1.4.0.zip`.

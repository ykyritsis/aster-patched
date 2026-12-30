# Aster Patched · 1.4.0

**You no longer need patches to import your games.** [Aster 1.4.0](https://github.com/LoZazaMastro/Aster/releases/tag/1.4.0) includes Hydra, Kryoto, Ascendara and RecompLauncher libraries, achievement support, automatic syncing and Steam hidden games. [Upstream credits](https://github.com/LoZazaMastro/Aster/blob/1.4.0/CREDITS.md)

> [!WARNING]
> **Unofficial and temporary. Expect patches to break with each Aster update.** Restore the original before updating. Never install the old 1.3.5 ZIP over 1.4.0.

## Optional patches

| Key | Patch | What it adds |
| --- | --- | --- |
| **1** | [Hydra downloads](docs/guide.md#hydra-downloads) | Choose supported direct downloads and manage the queue from Aster. ZIP extraction and manual program selection. |
| **2** | Xbox Game Bar | Pin **Win + G** under **Quick Settings → Performance** on ROG Ally and ROG Xbox Ally models. |
| **3** | Ascendara downloads | Use single-file links in the local download cache. |
| **4** | Kryoto downloads | Reuse matching download history and verify SHA-256 when supplied. |
| **5** | [Ally companion](docs/guide.md#ally-companion) | Check profile, power limits and battery. Open Armoury Crate for adjustments. |

**1345** selects all three download options and Ally companion. **A** also includes Game Bar. Direct HTTPS ZIPs and Windows installers only. Setup requires manual confirmation and execution. Live launcher links and Ally hardware still need Windows testing.

Aster’s built-in integrations work independently of these options.

## Install on Windows x64

1. [Download the source ZIP](https://github.com/ykyritsis/aster-patched/archive/refs/heads/main.zip), extract it and run **Build.bat** as a normal user. [Build requirements](docs/guide.md#build-on-your-windows-pc)
2. Quit Aster. Run **Install.bat** from the **generated package** as administrator.
3. Enter the numbers together or choose **A**, review the changes and type **YES**. Keep the package for **Restore.bat**.

Upgrading from 1.3.5? Use its original **Restore.bat** before updating. If Aster already updated, leave the old backup alone. [Upgrade and rollback guide](docs/guide.md)

---

Based on Aster by LoZazaMastro, https://github.com/LoZazaMastro/Aster

[Notice](NOTICE.md) · [License](LICENSE) · [Credits](THIRD_PARTY.md) · [1.3.5 screenshot archive](docs/screenshots.md)

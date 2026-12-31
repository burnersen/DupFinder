<div align="center">

# 🎞️ DupFinder

**English** · [Deutsch](README.de.md)

### Find duplicate videos by what they look like, not just by name or size.

**A content-aware duplicate video finder with a local web UI, for Windows. One EXE, nothing to install.**

*Powered by FFmpeg, which does the frame decoding. DupFinder is the detection, comparison and review layer around it.*

[![Windows x64](https://img.shields.io/badge/Windows-10%2F11%20x64-0078D6?logo=windows)](#-requirements)
[![Made with Go](https://img.shields.io/badge/Made%20with-Go-00ADD8?logo=go)](MANUAL.md#-building-from-source)
[![License: GPL v3](https://img.shields.io/badge/License-GPLv3-blue)](LICENSE)
[![Ko-fi](https://img.shields.io/badge/Ko--fi-Support%20me-FF5E5B?logo=kofi&logoColor=white)](https://ko-fi.com/burnersen)

**[⬇️ Download the latest release](https://github.com/burnersen/DupFinder/releases/latest)** · **[🌐 Website](https://tech.burnersen.de/en/tools/dupfinder-en/)** · **[🔏 Code signing policy](CODE_SIGNING.md)** · **[☕ Buy me a coffee](https://ko-fi.com/burnersen)**

<sub>🇩🇪 Auf Deutsch: [tech.burnersen.de/tools/dupfinder](https://tech.burnersen.de/tools/dupfinder/)</sub>

<img src=".github/screenshot.png" alt="The DupFinder web UI with one duplicate group: the same holiday video as 1080p H.264, 720p HEVC and 480p H.264 side by side, with size, bitrate, resolution and codec compared, the largest file preselected as Keep and the other two as Delete" width="860">

</div>

> 💜 **Using DupFinder and happy with it?** A ⭐ on GitHub is the easiest way to let me know,
> and it does more than you'd think: stars are how small projects like this one qualify for
> free code signing, which makes the Windows warning go away for everyone. Or
> [tell me what you use it for](https://github.com/burnersen/DupFinder/issues/new), I read every message.
> Thanks for being here!

---

> ⚠️ **Before you start:** DupFinder is free hobby software without any warranty, and you use it at your own risk. Check each group before you delete, and keep backups of anything irreplaceable. Details in the disclaimer at the end.

## ⚡ 30 seconds, no manual

1. Download `DupFinder.exe`, a single file with nothing to install.
2. Run it with one or more folders:
   ```
   DupFinder.exe "D:\Movies" "E:\Backup\Clips"
   ```
3. Your browser opens automatically. Review the duplicate groups and decide what to keep.

On first run DupFinder fetches FFmpeg automatically: no setup, no PATH fiddling, no dependencies.

---

## ✨ What DupFinder does

- 🧠 **Content-based, not name-based.** It samples a handful of frames per video and compares them with a perceptual hash (pHash). That catches duplicates even across **different containers, resolutions or re-encodes**, not just byte-identical copies (though those are detected too, without decoding).
- 🪟 **Local web UI.** Side-by-side comparison of each group: thumbnails, size, bitrate, resolution, codec and duration. The best value per column is highlighted, and the largest file is pre-selected as "keep".
- ⌨️ **Fast keyboard review.** Walk through groups and decide in seconds (see the [shortcuts](MANUAL.md#keyboard-shortcuts)).
- 🛡️ **Careful with your files.** "Delete" moves a file to the **Windows recycle bin** (recoverable), not a hard delete. If the recycle bin cannot take a file (bigger than its size limit, on a network drive or USB stick, or the bin is switched off for that drive), DupFinder keeps the file and tells you why, because Windows would otherwise delete it for good without asking. Decisions are remembered between runs and can be undone.
- 💾 **Cached.** Results are stored, so a second scan of the same files is near-instant: only new or changed files are re-examined.
- 🔒 **Stays on your machine.** The UI is served on this computer only (`127.0.0.1`), protected by a one-time key; nothing is uploaded anywhere.

---

## 💻 Requirements

- Windows 10/11 x64
- FFmpeg: downloaded automatically on first run into a `bin\` folder next to the EXE (or drop your own `ffmpeg.exe` / `ffprobe.exe` there)
- An internet connection on first run (for that one-time FFmpeg download)

---

## 🛡️ Windows SmartScreen / antivirus warnings

Windows or your antivirus may warn you the first time you run `DupFinder.exe`. The honest reason: **the EXE is not code-signed yet** (signing certificates cost hundreds of euros per year, and this is a free hobby project). Free code signing through the [SignPath Foundation](https://signpath.org) is planned and already prepared, as soon as DupFinder is known well enough to qualify; see the [code signing policy](CODE_SIGNING.md). Until then, unsigned Go binaries are common false-positive targets.

Every release is built by GitHub Actions from this repository ([release workflow](.github/workflows/release.yml)), never on a private PC.

You don't have to trust it blindly:

- **Scan it:** upload the EXE to [VirusTotal](https://www.virustotal.com) before running.
- **Read it:** the complete source code is in this repository.
- **Build it yourself:** see [building from source](MANUAL.md#-building-from-source).

If SmartScreen blocks the start: click **"More info" → "Run anyway"**.

---

## 📖 More

**[Full guide](MANUAL.md):** command line and exit codes, keyboard shortcuts, tuning for large libraries, where the files are, and building from source.

Found a bug or have a wish? [Open an issue](https://github.com/burnersen/DupFinder/issues), feedback is genuinely welcome.

## ☕ Support

DupFinder is free and made in my spare time. If it helped you, a ⭐ or a [coffee on Ko-fi](https://ko-fi.com/burnersen) is very welcome, but completely optional.

## ⚠️ Disclaimer

DupFinder is free hobby software, provided "as is", without any warranty, at your own risk. Look at a group before you delete, and keep backups of anything irreplaceable. As far as the law allows, the author is not liable for any damages or data loss. See sections 15 and 16 of the [license](LICENSE).

## 📜 License

DupFinder is free software under the [GNU General Public License, version 3](LICENSE), that version only (`GPL-3.0-only`).

- **Use it:** Anyone may use DupFinder free of charge, at home or at work, and read, change and share its source code.
- **The one condition:** Whoever passes on DupFinder or parts of it (unchanged, changed or built into a program of their own) must include the complete source code and pass everything on under the same license. A closed, paid product with DupFinder inside is therefore not possible.
- **Free of charge:** DupFinder is and stays free. The official source is [github.com/burnersen/DupFinder](https://github.com/burnersen/DupFinder): anyone asking money for DupFinder is selling you what you can get here for free.

Versions up to and including 1.0.1 were released under the PolyForm Noncommercial License 1.0.0; every later version is under the GPLv3.

### Code signing and privacy

What is signed, who approves it and what DupFinder sends over the network (only the FFmpeg download): [code signing policy](CODE_SIGNING.md). To uninstall, delete the folder; nothing is written to the registry.

### FFmpeg

DupFinder does **not** bundle FFmpeg. On first run it downloads one fixed build of the FFmpeg release 9.1 onto your machine (the "full" build of [gyan.dev](https://www.gyan.dev/ffmpeg/builds/), about 250 MB, pinned by size and SHA-256 in [`runtime.json`](runtime.json), mirrored in the release [`runtime-v1`](https://github.com/burnersen/DupFinder/releases/tag/runtime-v1)), or you provide your own copy. After an update of DupFinder that comes with a newer FFmpeg, a build DupFinder downloaded itself is replaced once; your own copy is never touched. FFmpeg is a separate work by the [FFmpeg project](https://ffmpeg.org) under its own license; DupFinder invokes it as an external program.

# DupFinder: full guide

**[← Back to the overview](README.md)**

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
- ⌨️ **Fast keyboard review.** Walk through groups and decide in seconds (see shortcuts below).
- 🛡️ **Careful with your files.** "Delete" moves a file to the **Windows recycle bin** (recoverable), not a hard delete. If the recycle bin cannot take a file (bigger than its size limit, on a network drive or USB stick, or the bin is switched off for that drive), DupFinder keeps the file and tells you why, because Windows would otherwise delete it for good without asking. Decisions are remembered between runs and can be undone.
- 💾 **Cached.** Results are stored, so a second scan of the same files is near-instant: only new or changed files are re-examined.
- 🔒 **Stays on your machine.** The UI is served on this computer only (`127.0.0.1`), protected by a one-time key; nothing is uploaded anywhere.

---

## 🚀 Usage

```
DupFinder.exe <folder> [more folders ...]
DupFinder.exe -version
```

You can also drag one or more folders onto `DupFinder.exe`. End DupFinder with **Quit** in the page or `Ctrl+C` in its window.

| Exit code | Meaning |
|---|---|
| `0` | Ended normally (Quit or `Ctrl+C`) |
| `1` | No folder given |
| `2` | Could not start; the message says why and what to do |

The web UI opens by itself at `http://127.0.0.1:8765` (the next free port is used if that one is busy). The link DupFinder opens carries a one-time key, new on every start: only that browser can use the UI, other web pages cannot reach it. If you close the tab, open the link shown in the DupFinder window again.

### Keyboard shortcuts

| Key | Action |
|---|---|
| `1`…`9` | Toggle file N between **Keep** and **Delete** |
| `Shift`+`1…9` | Mark file N as **Ignore** |
| `Enter` | Confirm the focused group (carries out the actions) |
| `S` | Skip the group (keep everything) |
| `U` | Undo the last decision |
| `↑` / `↓` | Move between groups |
| `?` | Show / hide the help panel |

**Actions:** *Keep* leaves the file. *Delete* moves it to the recycle bin, or keeps it and says why if the bin cannot take it. *Ignore* excludes the file from future scans but leaves it where it is.

---

## 🎛️ Tuning (optional environment variables)

DupFinder runs fine with no configuration. For large libraries you can tweak:

| Variable | Default | Effect |
|---|---|---|
| `DUPFINDER_FAST_SEEK` | on | Jump straight to the nearest keyframe when sampling frames (fastest). Set to `0` for slower, frame-accurate seeking. |
| `DUPFINDER_HWACCEL` | off | Decode on the GPU (NVDEC). Often **slower** than CPU for this short-sample workload; off by default. |
| `DUPFINDER_FFMPEG_CONCURRENCY` | CPU cores | Number of parallel FFmpeg processes. Raise on fast SSD/NVMe, lower for a single mechanical disk. |
| `DUPFINDER_HOME` | folder of the EXE | Keep `bin` and `.DupFinder.data` in another folder (for tests and special setups). |

---

## 📁 Where the files are

Everything stays next to `DupFinder.exe`, so DupFinder is portable: copy or delete the folder and it is gone.

| Path | What |
|---|---|
| `bin\ffmpeg.exe`, `bin\ffprobe.exe` | FFmpeg, downloaded on first run (or your own copy) |
| `.DupFinder.data\cache.json` | What DupFinder learned about each video, so a second scan is fast. Safe to delete. |
| `.DupFinder.data\ignored.json` | Files you chose to **Ignore** |
| `.DupFinder.data\session.json` | Groups you decided already |
| `.DupFinder.data\thumbs\` | Preview images |
| `.DupFinder.data\dupfinder.log` | Log file, at most 2 MB plus three older parts (`.log.1` to `.log.3`) |

If one of the JSON files cannot be read (e.g. after a power failure), DupFinder keeps it as `<name>.broken-<date>` next to it, says so, and starts without it. Because the data lives next to the EXE, put `DupFinder.exe` into a folder you may write to (not `C:\Program Files`).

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
- **Build it yourself:** see below.

If SmartScreen blocks the start: click **"More info" → "Run anyway"**.

---

## 🔨 Building from source

```
go build -o DupFinder.exe .
```

Requires Go 1.27.4, the version in `go.mod` (any Go from 1.21 on fetches it by itself). FFmpeg is **not** needed to build: it is downloaded at runtime, never embedded. A local build calls itself `dev`; `go test ./...` runs the tests.

Releases are built by the [release workflow](.github/workflows/release.yml) on GitHub: write `.github/release-notes/X.Y.Z.md`, then push a tag `vX.Y.Z`. The version comes from the tag only (a local build says `dev`); the release carries `DupFinder.exe` and `SHA256SUMS.txt`. It also writes name and version into the file properties (from [`winres/winres.json`](winres/winres.json)) and, once code signing is switched on, has the exe signed: see [`.signpath/README.md`](.signpath/README.md). "Run workflow" with "dry run" ticked builds and checks everything without publishing.

---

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

---

## 💬 Feedback & contributions

Found a bug or have a feature wish? Please open an issue on the [GitHub repository](https://github.com/burnersen/DupFinder/issues); feedback is genuinely welcome. Forks and pull requests are too.

---

## ☕ Support

DupFinder is free and made in my spare time, on my own hardware and electricity bill. If it saved you time or a pile of disk space and you'd like to say thanks, you can [drop a little something in the tip jar on Ko-fi](https://ko-fi.com/burnersen), it keeps motivation and coffee flowing. ☕ Completely optional, and either way: thank you for using it!

---

## ⚠️ Disclaimer

DupFinder is free hobby software, provided **"as is", without any warranty or condition of any kind**. It was built and tested with care, but you use it **at your own risk**. Look at a group before you delete, and keep backups of anything irreplaceable.

Where this README describes what DupFinder does, checks or never does, that is how it is designed to work, not a promise or guarantee: software can have bugs, and systems, services and other programs do not always behave as expected. As far as the applicable law allows, the author is not liable for any damages or data loss arising from the use of this software. See sections 15 and 16 of the [license](LICENSE).

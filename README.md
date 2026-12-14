# Gopull

<p align="center">
  <img src="docs/screenshots/download-type.png" alt="Gopull download type screen" width="720">
</p>

<p align="center">
  A keyboard-driven terminal UI for downloading YouTube videos, playlists, and audio.<br>
  Built in <strong>Go</strong> with <strong>Bubble Tea v2</strong>, <strong>Bubbles v2</strong>, and <strong>Lipgloss v2</strong>.
</p>

<p align="center">
  <img alt="Go 1.27.4+" src="https://img.shields.io/badge/Go-1.27.4%2B-00ADD8?logo=go&logoColor=white">
  <img alt="Bubble Tea v2" src="https://img.shields.io/badge/Bubble%20Tea-v2-00ADD8">
  <img alt="Lipgloss v2" src="https://img.shields.io/badge/Lipgloss-v2-00ADD8">
  <img alt="License: MIT" src="https://img.shields.io/badge/License-MIT-00D8A0">
</p>


Gopull wraps [yt-dlp](https://github.com/yt-dlp/yt-dlp) and [ffmpeg](https://ffmpeg.org/) in a small, Go-themed TUI. Pick a mode, paste a URL, choose a quality, and watch the download without touching a shell command or memorizing flags.

It can download a single video, a whole playlist, an audio playlist, or just the audio track — and it installs the tools it needs on first launch.

---

## Features

- **Four download modes** — video, playlist, audio playlist, or audio only.
- **Quality selection** — 144p up to 1440p, merged to MP4 with H.264/AAC when needed.
- **Metadata before downloading** — review the title, type, folder, URL, quality/format, estimated size, and playlist item count before anything starts.
- **Two-stage progress that makes sense** — yt-dlp downloads the video stream and its audio track separately. Gopull labels each stage ("Downloading video" → "Downloading audio" → "Finishing up") so the bar resetting is no longer confusing.
- **Playlist position** — see `Video 2/5` (or `Track 2/5` for audio playlists) while a playlist is downloading.
- **Zero manual setup** — on first run it creates `bin/`, downloads the right yt-dlp and ffmpeg binaries for your OS, and reuses a system ffmpeg if one is already installed.
- **Self-updating yt-dlp** — checked at most once every 24 hours, with a 5-second timeout so startup is never held hostage.
- **Friendly failures** — when a download fails, the error screen shows yt-dlp's actual `ERROR:` line instead of a bare `exit status 1`.
- **A real terminal UI** — responsive card layout, arrow selector, paste-friendly inputs, solid Go-blue chrome, and a gradient progress bar.
- **Paste support** — use your terminal's paste shortcut (`Cmd+V` on macOS, `Ctrl+Shift+V` on most Linux terminals).

---

## Screenshots

### Choose a source and quality

<table>
  <tr>
    <td align="center" width="50%">
      <img src="docs/screenshots/url-input.png" alt="Source URL input" width="440"><br>
      <sub>Paste a YouTube link</sub>
    </td>
    <td align="center" width="50%">
      <img src="docs/screenshots/quality.png" alt="Quality selection" width="440"><br>
      <sub>Pick a maximum resolution</sub>
    </td>
  </tr>
</table>

### Choose where to save, then review

<table>
  <tr>
    <td align="center" width="50%">
      <img src="docs/screenshots/download-folder.png" alt="Download folder input" width="440"><br>
      <sub>Default folder is <code>downloads/</code></sub>
    </td>
    <td align="center" width="50%">
      <img src="docs/screenshots/confirm.png" alt="Download confirmation" width="440"><br>
      <sub>Title, size, item count, and settings before starting</sub>
    </td>
  </tr>
</table>

### Watch every stage

<table>
  <tr>
    <td align="center" width="50%">
      <img src="docs/screenshots/downloading-video.png" alt="Downloading video stream" width="440"><br>
      <sub>The video stream is fetched first</sub>
    </td>
    <td align="center" width="50%">
      <img src="docs/screenshots/downloading-playlist.png" alt="Downloading a playlist item" width="440"><br>
      <sub>Playlist items are counted as they finish</sub>
    </td>
  </tr>
</table>

<p align="center">
  <img src="docs/screenshots/completed.png" alt="Download completed screen" width="520"><br>
  <sub>Done — the file is ready in the folder you chose</sub>
</p>

---

## Requirements

- **Go 1.27.4 or newer**
- A terminal with 256-color or truecolor support (iTerm2, Kitty, WezTerm, Ghostty, Windows Terminal, etc.)
- Internet access on first launch to download yt-dlp/ffmpeg, and of course to download media
- Roughly 100 MB of free disk space for the bundled tools

Prebuilt tool downloads are configured for:

| Platform | Architecture |
|---|---|
| macOS | Intel and Apple Silicon |
| Linux | x86-64 |
| Windows | x86-64 |

> **Note:** Gopull was developed and tested primarily on macOS.

---

## Clone and run

The only software requirement to build and run Gopull from source is **Go 1.27.4 or newer**. Gopull downloads yt-dlp and ffmpeg on its first launch.

### Install Go

- **Mac (Intel or Apple Silicon):** Install [MacPorts](https://www.macports.org/install.php), then run `sudo port install go`. If this installs a Go version older than 1.27.4, install a current version using the [official Go instructions](https://go.dev/doc/install).
- **Linux (Ubuntu/Debian):** Run `sudo apt update && sudo apt install golang-go`. If this installs a Go version older than 1.27.4, install a current version using the [official Go instructions](https://go.dev/doc/install).
- **Windows:** Run `winget install GoLang.Go` in PowerShell.

Check the installed version with `go version`.

```bash
git clone https://github.com/Abdelrhman1326/Gopull.git
cd Gopull

# Run it directly
go run .
```

On the first launch, Gopull:

1. Creates a `bin/` folder.
2. Downloads yt-dlp and ffmpeg for your platform (or reuses a system `ffmpeg` if one is available).
3. Opens the download-type screen.

The first launch can take a little while. Later launches are fast, because the tools are cached in `bin/`.

### Build a standalone binary

```bash
go build -o gopull .
./gopull
```

On Windows:

```powershell
go build -o gopull.exe .
.\gopull.exe
```

`bin/` and `downloads/` are created **relative to the directory you launch Gopull from**. Run the binary from the folder where you want those directories to live, or set the download folder explicitly in the UI.

---

## Usage

1. Choose a download type: **Video**, **Playlist**, **Audio playlist**, or **Audio**.
2. Paste the source URL and press `enter`.
3. For video/playlist modes, choose a maximum quality.
4. Confirm or edit the download folder.
5. Review the fetched metadata and press `y` to start.

### Keybindings

| Key | Action |
|---|---|
| `↑` / `↓` | Move the selection |
| `enter` | Select / continue |
| `esc` | Go back |
| `y` | Start the download |
| `n` / `esc` | Cancel the confirmation |
| `enter` | Download another item from the Done screen |
| `ctrl+c` | Quit |

### Output layout

```text
downloads/
├── Video title.mp4
├── Playlist title/
│   ├── 001 - First video.mp4
│   └── 002 - Second video.mp4
└── Audio title.mp3
```

Single videos and audio tracks are named after their title. Playlists get their own folder and keep their original order with a numbered prefix.

---

## How it works

Gopull is a standard Bubble Tea application: a `Model`, an `Update` function, and a `View` function, with background work running in commands.

```text
main.go
  └── ui.Model ── Init ──► tools.Setup()        install/update yt-dlp + ffmpeg
        │
        ├── Update(KeyPressMsg) ──────────────► screen transitions
        ├── Update(downloadProgressMsg) ──────► progress bar + stage labels
        └── View() ───────────────────────────► Lipgloss-rendered card
```

- `internal/downloader` builds the yt-dlp argument lists for the four modes.
- `internal/parser` turns yt-dlp's `--progress-template` JSON into typed progress structs.
- `internal/runner` streams yt-dlp output line by line and surfaces the last `ERROR:` line on failure.
- `internal/tools` handles installation, updates, path resolution, and metadata fetching.
- `internal/ui` owns the state machine, screens, and styling.

Two details worth calling out:

- **Stream stage detection** — yt-dlp writes each stream to a temp file (`.f160.mp4`, `.f140.m4a`). Gopull inspects that filename to label the current stage as video or audio, instead of adding extra progress fields.
- **Playlist position** — playlist output filenames include a `%(playlist_index)03d - ` prefix. Gopull reads it back to show `Video 2/5` without another network request.

All color and layout rules live in `internal/ui/styles.go`. `view.go` only composes screen pieces, and no other file imports Lipgloss.

---

## Project structure

```text
Gopull/
├── main.go                     # program entry point + message forwarding
├── internal/
│   ├── ui/                     # model, update, views, styling, screen logic
│   │   ├── model.go
│   │   ├── update.go
│   │   ├── view.go
│   │   ├── styles.go           # the only place Lipgloss is configured
│   │   ├── logicApi.go         # commands bridging UI and downloader/tools
│   │   ├── enums.go
│   │   └── messages.go
│   ├── downloader/             # yt-dlp argument builders per mode
│   ├── parser/                 # progress JSON parsing
│   ├── runner/                 # child-process output streaming
│   ├── tools/                  # setup, install, update, metadata fetching
│   └── tests/                  # scratch integration tests
├── docs/screenshots/           # README images
├── go.mod
└── LICENSE
```

---

## Troubleshooting

**The first run is slow or appears stuck.**
It is downloading yt-dlp and ffmpeg. Give it a minute on a normal connection. If it fails, check your network and try again; deleting `bin/` forces a clean reinstall.

**ffmpeg is not found.**
Gopull first looks for a bundled binary in `bin/`, then falls back to `ffmpeg` on your `PATH`. You can point the installer at a custom archive with:

```bash
GOPULL_FFMPEG_URL="https://example.com/ffmpeg.zip" go run .
```

**I want to force a yt-dlp update check.**
Gopull checks at most once every 24 hours and records the attempt in `bin/.ytdlp-last-check`. Delete that file and restart to check again.

**Where did my download go?**
The folder is relative to where you launched Gopull. The default is `downloads/`; the confirmation screen shows the exact folder before the download starts.

**A download fails immediately.**
The error screen shows yt-dlp's own message (for example, a private, removed, or region-locked video). Fix the URL or try a different item and press `enter` to go back.

---

## Tech stack

| Layer | Technology |
|---|---|
| Language | Go |
| TUI runtime | [Bubble Tea v2](https://github.com/charmbracelet/bubbletea) |
| Components | [Bubbles v2](https://github.com/charmbracelet/bubbles) (list, text input) |
| Styling | [Lipgloss v2](https://github.com/charmbracelet/lipgloss) |
| Media engine | [yt-dlp](https://github.com/yt-dlp/yt-dlp) |
| Processing | [ffmpeg](https://ffmpeg.org/) |

---

## License

MIT — see [LICENSE](LICENSE).

## Acknowledgements

- [Charm](https://charm.sh/) for Bubble Tea, Bubbles, and Lipgloss.
- [yt-dlp](https://github.com/yt-dlp/yt-dlp) for the downloading engine.
- [ffmpeg](https://ffmpeg.org/) for merging, converting, and tagging media.

> Download only content you have the right to download, and respect the terms of service of the sites you use.

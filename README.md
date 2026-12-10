# Music-Cli

A terminal-based music player with a clean, modern interface. Manage your local music library, create playlists, search YouTube, and stream music — all from the command line.

![Go Version](https://img.shields.io/badge/Go-1.25+-00ADD8?style=flat&logo=go)
![License](https://img.shields.io/badge/License-MIT-green)

---

## Features

- **Studio TUI Shell** — Responsive multi-panel layout (left navigation rail + titled panels on wide terminals, compact top bar on narrow terminals), persistent player dock, `?` shortcuts overlay, and `:` / `Ctrl+P` Command Palette
- **7 Live-Previewable Themes** — Press `T` for Theme Studio (`Catppuccin Mocha`, `Tokyo Night`, `Amber Studio`, `Gruvbox Warm`, `Rose Pine`, `Nord Frost`, `Emerald Vinyl`), saved automatically across sessions
- **Real-Time Audio Visualizer & VU Meter** — Live 24-band Hann-windowed FFT spectrum & mirrored waveform driven by actual PCM audio samples, plus a stereo `L`/`R` peak VU meter
- **Cassette, Vinyl & Cover Deck Views** — Press `c` in Now Playing to switch between procedural mosaic Cover Art, an animated Retro Cassette Tape deck, and a Spinning Vinyl Turntable with a progress-tracking tonearm
- **Waveform Scrubber & Click-to-Seek** — SoundCloud-style variable-height waveform progress bar with keyboard (`←/→`, `[/]`) and mouse click-to-seek
- **Local Playback & Queue Control** — Play MP3, WAV, and FLAC files with Shuffle (`z`), Repeat (`Off` / `All` / `One`), interactive Up Next queue jumping, and perceptual volume control
- **Library Management & Master-Detail Playlists** — Live filtering (`/`), sorting (`o`), reordering (`K`/`J`), confirmation modals (`d`), and live playlist track previews
- **URL & Liked Music Import** — Import YouTube, YouTube Music, and Spotify playlists/albums/tracks or Liked Music by URL (plus Exportify CSV / Spotify JSON)
- **YouTube Streaming & Genre Discovery** — Search and stream via `yt-dlp`, or browse curated picks across 12+ genres
- **Accessibility & Fallbacks** — Honors `NO_COLOR`, `TERM=dumb`, `MUSIC_ASCII=1`, and `MUSIC_REDUCED_MOTION=1` with display-width-safe CJK/emoji alignment

---

## Installation

### Option 1: 1-Click Windows Setup (Easiest — All Batteries Included)

Download the single installer from [GitHub Releases](https://github.com/GhanshyamJha05/music-Cli/releases):

- **Windows Setup**: **`music-cli-windows-setup.exe`**

Double-click to install. It automatically:
- Bundles `music.exe`, `yt-dlp.exe`, and `ffmpeg.exe` (no external downloads or Go installation needed).
- Adds `music` to your system PATH so you can type `music` in PowerShell or CMD.
- Creates an optional desktop & Start Menu shortcut.

---

### Option 2: Pre-compiled Standalone Binaries

Download directly from [GitHub Releases](https://github.com/GhanshyamJha05/music-Cli/releases):

| Platform | File |
|----------|------|
| Windows (Installer) | `music-cli-windows-setup.exe` |
| Windows (Standalone) | `music-Cli-windows.exe` |
| macOS | `music-Cli-macos` |
| Linux | `music-Cli-linux` |

### Option 2: Build from Source

```bash
# Clone the repo
git clone https://github.com/GhanshyamJha05/music-Cli.git
cd music-Cli

# Build
go build -o music-Cli .

# Run
./music-Cli
```

### Option 3: Install with Go

```bash
go install github.com/GhanshyamJha05/music-Cli@latest
```

---

### Linux (Arch Linux / Ubuntu / Debian / WSL)

On Linux, `beep` / `oto` requires ALSA development headers to compile and run audio:

```bash
# Arch Linux
sudo pacman -S alsa-lib yt-dlp ffmpeg

# Ubuntu / Debian / WSL
sudo apt update && sudo apt install -y libasound2-dev yt-dlp ffmpeg
```

---

## Prerequisites

For **online streaming** (YouTube search/recommendations), you need:

```bash
# yt-dlp — YouTube download tool
# Arch Linux:
sudo pacman -S yt-dlp
# Ubuntu/Debian:
sudo apt install yt-dlp
# Or via pip:
pip install yt-dlp

# ffmpeg — Required for audio extraction
# Arch Linux:
sudo pacman -S ffmpeg
# Ubuntu/Debian:
sudo apt install ffmpeg
# macOS:
brew install ffmpeg
# Windows: winget install Gyan.FFmpeg
```

> **Note:** Local playback works without these dependencies.

---

## Usage

### Quick Start

```bash
# Run the app
./music-Cli

# Or with Go
go run .

# CLI flags & accessibility options
./music-Cli --help
./music-Cli --version
./music-Cli --no-color        # also honors NO_COLOR=1 / TERM=dumb
./music-Cli --ascii           # ASCII borders & symbols (also MUSIC_ASCII=1)
./music-Cli --reduced-motion  # disable equalizer & spinner animations
./music-Cli --no-mouse        # disable mouse capture
```

### Terminal Compatibility

- **Required**: Interactive TTY, UTF-8 (or `--ascii`), minimum grid **50×14** (recommended **84×24+** for persistent left navigation rail and side-by-side Now Playing queue).
- **Enhanced**: Truecolor & adaptive light/dark palettes, mouse click/wheel navigation (hold `Shift` or your terminal's selection bypass modifier to select text), sub-cell progress bars (`▏▎▍▌▋▊▉█`), animated equalizer bars.
- **Fallbacks**: Automatically honors `NO_COLOR`, `TERM=dumb`, `MUSIC_ASCII=1`, and `MUSIC_REDUCED_MOTION=1`. Below `50×14`, displays a resize prompt instead of breaking layout.

### Keyboard Shortcuts

#### Global (when not typing in a text field)

| Key | Action |
|-----|--------|
| `0` | Home Studio dashboard |
| `1`–`7` | Quick-jump to Library, Search, Playlists, Add Song, Online Browse, Recommended, Import |
| `n` | Open Now Playing Studio |
| `:` / `Ctrl+P` | Open Command Palette |
| `T` | Open Theme Studio (7 palettes with live preview: Catppuccin Mocha, Tokyo Night, Amber Studio, Gruvbox Warm, Rose Pine, Nord Frost, Emerald Vinyl) |
| `z` | Toggle Shuffle mode |
| `v` | Cycle Visualizer mode (`Spectrum` / `Waveform` / `Minimal`) |
| `c` | Cycle Deck view (`Cover` / `Cassette` / `Vinyl`) in Now Playing |
| `?` / `F1` | Open Keyboard Shortcuts help overlay |
| `Ctrl+C` | Quit cleanly |

#### Home Screen

| Key | Action |
|-----|--------|
| `↑`/`↓` or `k`/`j` | Navigate launchpad |
| `Enter` | Open selected view |
| `1`–`7` | Jump directly to section |
| `Space` / `p` | Pause/Resume (when a track is loaded) |
| `n` | Now Playing Studio |
| `q` | Quit |

#### Library / Playlist Detail

| Key | Action |
|-----|--------|
| `↑`/`↓` or `k`/`j` | Navigate tracks |
| `g`/`G` or `Home`/`End` | Jump to top / bottom |
| `PgUp`/`PgDn` | Page scroll |
| `/` | Live filter library (in Library; `Esc` clears) |
| `o` | Cycle sort (`Order` / `Title` / `Artist` / `Duration`, in Library) |
| `Enter` | Play song |
| `Space` / `p` | Pause/Resume |
| `s` | Stop |
| `Tab` / `>` | Skip to next track |
| `Shift+Tab` / `<` | Skip to previous track |
| `K` / `Ctrl+↑` | Move selected song UP (when sorted by `Order`) |
| `J` / `Ctrl+↓` | Move selected song DOWN (when sorted by `Order`) |
| `a` | Add to playlist (Library) |
| `d` | Remove song (opens confirmation dialog) |
| `r` | Cycle loop mode (`Off` / `All` / `One`) |
| `+`/`-` | Volume up/down |
| `n` | Now Playing Studio |
| `Esc` / `h` | Back |

#### Now Playing Studio

| Key | Action |
|-----|--------|
| `Space`/`p` | Pause/Resume |
| `s` | Stop & clear queue |
| `>` / `Tab` | Next track |
| `<` / `Shift+Tab` | Previous track |
| `↑`/`↓` + `Enter` | Browse & jump in Up Next queue |
| `←`/`→` or `,`/`.` | Seek ±5 seconds |
| `[` / `]` | Seek ±15 seconds |
| `Mouse click` | Click anywhere on waveform scrubber to seek |
| `z` | Toggle Shuffle |
| `r` | Cycle loop (`Off` / `All` / `One`) |
| `v` | Cycle visualizer (`Spectrum` / `Waveform` / `Minimal`) |
| `c` | Cycle deck centerpiece (`Cover` / `Cassette` / `Vinyl`) |
| `+`/`-` | Volume up/down |
| `l` | Library |
| `Esc` / `h` | Back |

#### Search

| Key | Action |
|-----|--------|
| `/` | Focus search input |
| `Enter` | Submit search / Play |
| `↑`/`↓` | Navigate results |
| `Esc` | Back |

#### Playlists

| Key | Action |
|-----|--------|
| `↑`/`↓` | Navigate |
| `Enter` | Open playlist |
| `c` | Create playlist |
| `i` | Import playlist / liked music from URL |
| `d` | Delete playlist |
| `h` | Back |

#### Online Browse

| Key | Action |
|-----|--------|
| `Enter` or `/` | Focus search input |
| `↑`/`↓` | Navigate results |
| `Enter` (on result) | Stream & play |
| `s` | Save to library |
| `Esc` | Back |

#### Recommended

| Key | Action |
|-----|--------|
| `↑`/`↓` | Navigate genres |
| `Enter` | Load genre picks |
| `↑`/`↓` (in results) | Navigate tracks |
| `Enter` (on track) | Play |
| `s` / `a` | Save to library |
| `b` / `Esc` | Back to genres |
| `h` | Back to Home |

#### Import URL / Liked (`7` from Home, `i` from Playlists)

| Key | Action |
|-----|--------|
| `Enter` | Fetch tracks from URL or CSV/JSON file |
| `Tab` | Cycle browser cookies (`None`, `chrome`, `edge`, `firefox`, `brave`, `cookies.txt`) |
| `Ctrl+L` | Quick-fill YouTube Music Liked Music (`list=LM`) |
| `Ctrl+K` | Open YouTube Cookies Setup (paste `Copy as cURL` or `cookies.txt` path) |
| `Ctrl+O` | Open Spotify Account (OAuth PKCE) setup |
| `Esc` | Back |

#### Import Preview

| Key | Action |
|-----|--------|
| `↑`/`↓` | Navigate tracks |
| `Space` | Toggle track selection |
| `a` | Select all / Deselect all |
| `e` | Edit destination playlist name |
| `t` | Toggle save to playlist vs. Library only |
| `Enter` | Import selected tracks |
| `Esc` | Back |

---

## Adding Songs

### Method 1: Manual Entry

1. Press `4` on the home screen
2. Fill in the fields:
   - **Title** (required)
   - **Artist**
   - **Album**
   - **Genre**
   - **File Path** (required) — Full path to audio file
   - **Duration** (optional — auto-detected if left blank)
3. Press `Enter` to submit

### Example

```
Title:    Bohemian Rhapsody
Artist:   Queen
Album:    A Night at the Opera
Genre:    Rock
FilePath: C:\Music\queen-bohemian-rhapsody.mp3
Duration: (leave blank — auto-detected)
```

### Method 2: From YouTube

1. Press `5` for Online Browse
2. Search for a song (or paste a YouTube / Spotify URL directly)
3. Select a result
4. Press `s` to save to library

### Method 3: Import Playlists & Liked Music by URL

Any **public or unlisted** YouTube, YouTube Music, or Spotify playlist/album/track works **just by pasting the URL** (no login or cookies needed):

1. Press `7` on the home screen (or `i` inside Playlists)
2. Paste any URL or file path and press `Enter`:
   - **YouTube / YouTube Music playlist or track**: `https://music.youtube.com/playlist?list=...` or `https://www.youtube.com/playlist?list=...`
   - **Spotify playlist / album / track**: `https://open.spotify.com/playlist/...` or `https://spotify.link/...` (works with no login!)
   - **Spotify CSV / JSON export**: paste a local path to an [Exportify](https://exportify.net) `.csv` or Spotify `YourLibrary.json` / `Playlist1.json`
3. Review/toggle tracks in the preview screen (`Space` to toggle, `e` to rename the playlist) and press `Enter` to import!

#### Importing "Liked Music" (Easiest Ways)

Because `music.youtube.com/playlist?list=LM` and `open.spotify.com/collection/tracks` are private and use the same URL for every user, pick whichever method is easiest for you:

- **Easiest (10 seconds — No Cookies, No DevTools, Just a URL)**:
  - **YouTube Music**: Open *Liked Music* → tap `⋮` → **Add to playlist** → **New playlist** (set visibility to **Unlisted**) → **Share → Copy link** → paste that URL into `music` (`7`).
  - **Spotify**: Open *Liked Songs* → `Ctrl+A` → right-click → **Add to playlist** → **New playlist** → **Share → Copy link** → paste that URL into `music` (`7`).
    *(Note: public Spotify links load up to 100 tracks. For larger Liked Songs libraries, download a 1-click CSV from [Exportify](https://exportify.net) and paste the `.csv` path into `music`.)*
- **Direct YouTube Music `list=LM` via Cookies**:
  - **Firefox users**: Press `Ctrl+L` → `Tab` to select `firefox` → `Enter` (Firefox works even while open).
  - **Chrome / Edge / Brave on Windows** *(browsers lock their cookie DB while open)*:
    1. Open `music.youtube.com` (signed in) → press `F12` → **Network** tab → press `F5` to reload.
    2. Right-click any `music.youtube.com` request → **Copy** → **Copy as cURL**.
    3. In `music` (`7`), press `Ctrl+K`, paste, and press `Enter` (saved once to `~/.music-Cli/cookies.txt`).
- **Direct Spotify Liked Songs via OAuth PKCE**: Press `Ctrl+O` on the Import screen to connect a Spotify Client ID (`http://127.0.0.1:8888/callback`).

---

## Project Structure

```
music-Cli/
├── main.go                          # Entry point
├── internal/
│   ├── library/
│   │   └── library.go               # Song/Playlist model + JSON persistence
│   ├── online/
│   │   ├── cookies.go               # YouTube cookies.txt & Copy-as-cURL parser
│   │   ├── import.go                # YouTube, YT Music, Spotify & CSV/JSON importer
│   │   ├── spotify_auth.go          # Optional Spotify OAuth PKCE & Web API client
│   │   ├── ytdlp.go                 # YouTube search, caching & prefetch via yt-dlp
│   │   └── recommendations.go       # Genre-based recommendations
│   ├── player/
│   │   ├── analyzer.go              # Real-time 512-pt FFT spectrum & L/R VU analyzer
│   │   └── player.go                # Audio playback engine (beep)
│   └── ui/
│       ├── app.go                   # App model, tick loops & initialization
│       ├── components.go            # Responsive shell, song table, player dock & modals
│       ├── keymap.go                # Centralized keybindings & width-aware hint bar
│       ├── update.go                # Keyboard/mouse handling & state transitions
│       ├── view.go                  # Screen renderers
│       └── styles.go                # Semantic themes, glyphs, width helpers & widgets
├── go.mod
├── go.sum
└── README.md
```

---

## Data Storage

Library data is stored at:

| OS | Path |
|----|------|
| Windows | `C:\Users\YOU\.music-Cli\library.json` |
| macOS/Linux | `~/.music-Cli/library.json` |

Cached downloads (auto-cleaned after 7 days):

| OS | Path |
|----|------|
| Windows | `C:\Users\YOU\.music-Cli\cache\` |
| macOS/Linux | `~/.music-Cli/cache/` |

---

## Configuration & Data Storage

User library, cached downloads (auto-cleaned after 7 days), and UI theme preference (`ui_theme.txt`) are stored under `~/.music-Cli/` (or `%USERPROFILE%\.music-Cli\` on Windows):

- Default volume: 70%
- Default theme: `Catppuccin Mocha` (switchable via `T` and persisted in `ui_theme.txt`)
- Cache cleanup: 7 days
- Online search timeout: 60 seconds (retries up to 3 times with exponential backoff)
- Download timeout: 3 minutes (retries up to 3 times with exponential backoff)

### Requirements

- Go 1.25+
- yt-dlp (for online features)
- ffmpeg (for audio extraction)

### Build

```bash
# Local build
go build -o music-Cli .

# Build for Windows
GOOS=windows GOARCH=amd64 go build -o music-Cli.exe .

# Build for macOS
GOOS=darwin GOARCH=arm64 go build -o music-Cli-macos .

# Build for Linux
GOOS=linux GOARCH=amd64 go build -o music-Cli-linux .
```

### Run Tests

```bash
go test ./...
```

---

## Tech Stack

| Component | Library |
|-----------|---------|
| TUI Framework | [bubbletea](https://github.com/charmbracelet/bubbletea) |
| Styling | [lipgloss](https://github.com/charmbracelet/lipgloss) |
| Input Fields | [bubbles](https://github.com/charmbracelet/bubbles) |
| Audio Playback | [beep](https://github.com/faiface/beep) |
| YouTube | [yt-dlp](https://github.com/yt-dlp/yt-dlp) |

---

## Roadmap

- [x] Shuffle mode
- [x] Repeat modes (one/all/off)
- [x] Seek (keyboard & waveform click-to-seek)
- [x] Procedural cover art, Cassette & Vinyl decks
- [x] Real-time FFT spectrum visualizer & stereo VU meter
- [x] Persistent UI theme selection (`Theme Studio`)
- [ ] Crossfade between tracks
- [ ] Real album art thumbnail rendering (ID3 / YouTube)
- [ ] Synced lyrics support (`.lrc` / LRCLIB)
- [ ] Keyboard media key support
- [ ] Plugin system

---

## Contributing

Contributions are welcome! Please open an issue first to discuss what you'd like to change.

1. Fork the repo
2. Create a feature branch (`git checkout -b feature/amazing`)
3. Commit your changes (`git commit -m 'Add amazing feature'`)
4. Push to the branch (`git push origin feature/amazing`)
5. Open a Pull Request

---

## License

MIT License — see [LICENSE](LICENSE) for details.

---

## Acknowledgments

- Built with [Bubbletea](https://github.com/charmbracelet/bubbletea) TUI framework
- Audio powered by [Beep](https://github.com/faiface/beep)
- Online streaming via [yt-dlp](https://github.com/yt-dlp/yt-dlp)

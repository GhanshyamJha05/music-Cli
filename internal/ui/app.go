package ui

import (
	"context"
	"sort"
	"strings"
	"sync/atomic"
	"time"

	"github.com/GhanshyamJha05/music-Cli/internal/library"
	"github.com/GhanshyamJha05/music-Cli/internal/online"
	"github.com/GhanshyamJha05/music-Cli/internal/player"

	"github.com/charmbracelet/bubbles/spinner"
	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
)

const (
	minTermWidth  = 50
	minTermHeight = 14
	sidebarWidth  = 22
)

// Screen identifiers
type Screen int

const (
	ScreenNone Screen = iota - 1
	ScreenHome
	ScreenLibrary
	ScreenSearch
	ScreenPlaylists
	ScreenPlaylistDetail
	ScreenNowPlaying
	ScreenAddSong
	ScreenCreatePlaylist
	ScreenAddToPlaylist
	ScreenOnlineSearch  // online browse entry
	ScreenOnlineResults // online results list
	ScreenRecommended   // genre picker
	ScreenImport        // import playlist / liked music by URL or file
	ScreenImportPreview // preview & confirm imported tracks
	ScreenSpotifyAuth   // optional Spotify OAuth PKCE setup
	ScreenYTCookies     // YouTube cookies.txt / Copy-as-cURL setup
)

// LoopMode represents queue repeat behavior
type LoopMode int

const (
	LoopOff LoopMode = iota // stop at end of queue
	LoopAll                 // repeat the entire queue
	LoopOne                 // repeat the current track
)

// SortMode controls Library ordering
type SortMode int

const (
	SortCustom SortMode = iota
	SortTitle
	SortArtist
	SortDuration
)

func (s SortMode) Label() string {
	switch s {
	case SortTitle:
		return "Title"
	case SortArtist:
		return "Artist"
	case SortDuration:
		return "Duration"
	default:
		return "Order"
	}
}

// confirmKind identifies a pending destructive action
type confirmKind int

const (
	confirmNone confirmKind = iota
	confirmRemoveSong
	confirmDeletePlaylist
	confirmRemoveFromPlaylist
)

// tickMsg is sent every second to update the progress bar and status timer
type tickMsg time.Time

// vizTickMsg drives smooth equalizer animation while playing
type vizTickMsg time.Time

// App is the root bubbletea model
type App struct {
	screen     Screen
	prevScreen Screen
	lib        *library.Library
	pl         *player.Player

	// ── Theme & Accessibility ──────────────────────────────────────────────
	theme         Theme
	themePreset   ThemePreset
	noColor       bool
	asciiMode     bool
	reducedMotion bool
	vizMode       VizMode
	deckMode      DeckMode

	// ── Per-screen cursors (never share a cursor across screens) ───────────
	homeCursor        int
	libCursor         int
	searchCursor      int
	playlistCursor    int
	playlistDetCursor int
	onlineCursor      int
	recCursor         int // genre picker cursor
	addToPLCursor     int
	queueCursor       int // Up Next queue cursor on NowPlaying

	// currently viewed playlist (stored by ID to avoid stale slice pointers)
	activePlaylistID string

	// currently playing
	nowPlayingSong *library.Song
	queueSongs     []library.Song
	origQueueSongs []library.Song
	queueIndex     int
	loopMode       LoopMode
	shuffleMode    bool
	playErr        string

	// async generation counters to discard superseded background results
	playGen       uint64
	onlineGen     uint64
	recGen        uint64
	importGen     uint64
	tickActive    bool
	vizTickActive bool
	vizFrame      int

	// library filter & sort
	libFilterInput textinput.Model
	libFiltering   bool
	libSort        SortMode

	// local search
	searchInput   textinput.Model
	searchResults []library.Song
	searchActive  bool

	// add song form
	addSongFields []textinput.Model
	addSongFocus  int

	// create playlist
	createPLInput textinput.Model

	// add to playlist selection
	addToPLSongID string

	// modals & overlays
	showHelp          bool
	showThemePicker   bool
	themeCursor       int
	themeBefore       ThemePreset
	showPalette       bool
	paletteInput      textinput.Model
	paletteCursor     int
	confirmKind       confirmKind
	confirmTitle      string
	confirmMessage    string
	confirmTargetID   string
	confirmTargetName string
	confirmYes        bool

	// status messages
	statusMsg     string
	statusIsError bool
	statusTimer   int

	// terminal size
	width  int
	height int

	// loading spinner & elapsed timer
	spinner      spinner.Model
	loadingSince time.Time

	// ── Online search ──────────────────────────────────────────────────────
	onlineInput   textinput.Model
	onlineResults []online.OnlineTrack
	onlineLoading bool
	onlineErr     string

	// ── Recommended ────────────────────────────────────────────────────────
	recActiveGenre *online.Genre
	recResults     []online.OnlineTrack // separate from onlineResults
	recLoading     bool
	recErr         string
	recResCursor   int // cursor inside rec results list

	// ── Import URL / Playlist / Liked Music ────────────────────────────────
	importInput          textinput.Model
	importReturnScreen   Screen
	importCookieIdx      int
	importLoading        bool
	importErr            string
	importResult         *online.ImportPlaylistResult
	importSelected       []bool
	importAlreadySaved   []bool
	importCursor         int
	importPLNameInput    textinput.Model
	importEditingPLName  bool
	importSaveToPlaylist bool

	// ── Spotify OAuth ──────────────────────────────────────────────────────
	spotifyClientIDInput textinput.Model
	spotifyAuthLoading   bool
	spotifyAuthErr       string
	spotifyAuthCancel    context.CancelFunc

	// ── YouTube Cookies Setup ──────────────────────────────────────────────
	ytCookiesInput textinput.Model
	ytCookiesErr   string

	// ── Program reference for event-driven messages ────────────────────────
	program atomic.Pointer[tea.Program]
}

// NewApp initializes the TUI application
func NewApp() *App {
	noColor, ascii, reduced := DetectEnvCapabilities()
	preset := LoadSavedThemePreset()
	theme := NewTheme(preset, noColor, ascii, reduced)

	lib, loadErr := library.Load()
	if loadErr != nil {
		lib = &library.Library{}
	}
	pl := player.Get()

	// Library filter input
	lf := textinput.New()
	lf.Placeholder = "Filter tracks by title, artist, album, genre..."
	lf.CharLimit = 100

	// Command palette input
	pi := textinput.New()
	pi.Placeholder = "Type a command (e.g. theme, shuffle, library, import)..."
	pi.CharLimit = 80

	// Search input
	si := textinput.New()
	si.Placeholder = "Search songs, artists, albums, genres..."
	si.CharLimit = 100

	// Add song form fields: Title, Artist, Album, Genre, FilePath, Duration
	fields := make([]textinput.Model, 6)
	placeholders := []string{"Title", "Artist", "Album", "Genre", "File Path (.mp3/.wav/.flac)", "Duration (leave blank to auto-detect)"}
	for i := range fields {
		fields[i] = textinput.New()
		fields[i].Placeholder = placeholders[i]
		fields[i].CharLimit = 200
	}
	fields[0].Focus()

	// Playlist name input
	pli := textinput.New()
	pli.Placeholder = "Playlist name..."
	pli.CharLimit = 80

	// Online search input
	oi := textinput.New()
	oi.Placeholder = "Search YouTube or paste a YouTube / Spotify URL..."
	oi.CharLimit = 200

	// Import URL / file input
	ii := textinput.New()
	ii.Placeholder = "https://music.youtube.com/playlist?list=... or https://open.spotify.com/playlist/..."
	ii.CharLimit = 500

	// Import playlist name input
	ipl := textinput.New()
	ipl.Placeholder = "Playlist name..."
	ipl.CharLimit = 80

	// Spotify Client ID input
	sci := textinput.New()
	sci.Placeholder = "Spotify Client ID (from developer.spotify.com)"
	sci.CharLimit = 100
	if auth, err := online.LoadSpotifyAuth(); err == nil && auth != nil && auth.ClientID != "" {
		sci.SetValue(auth.ClientID)
	}

	// YouTube cookies / Copy-as-cURL input
	yci := textinput.New()
	yci.Placeholder = "Paste 'Copy as cURL' from Chrome/Edge DevTools, Cookie header, or cookies.txt path"
	yci.CharLimit = 16384

	sp := spinner.New()
	if ascii {
		sp.Spinner = spinner.Line
	} else {
		sp.Spinner = spinner.Dot
	}
	sp.Style = theme.Accent

	// Clean old cache files on startup (10s timeout, non-blocking)
	go func() {
		ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
		defer cancel()
		online.CleanCache(ctx)
	}()

	app := &App{
		screen:               ScreenHome,
		prevScreen:           ScreenNone,
		lib:                  lib,
		pl:                   pl,
		theme:                theme,
		themePreset:          preset,
		noColor:              noColor,
		asciiMode:            ascii,
		reducedMotion:        reduced,
		vizMode:              VizSpectrum,
		libFilterInput:       lf,
		paletteInput:         pi,
		searchInput:          si,
		addSongFields:        fields,
		createPLInput:        pli,
		onlineInput:          oi,
		importInput:          ii,
		importReturnScreen:   ScreenHome,
		importPLNameInput:    ipl,
		importSaveToPlaylist: true,
		spotifyClientIDInput: sci,
		ytCookiesInput:       yci,
		spinner:              sp,
	}

	// When current track finishes, auto-advance queue via event-driven message
	pl.OnFinish = func() {
		if p := app.program.Load(); p != nil {
			p.Send(songFinishedMsg{})
		}
	}

	if loadErr != nil {
		app.statusMsg = "Warning: could not load library: " + loadErr.Error()
		app.statusIsError = true
		app.statusTimer = 4
	}

	return app
}

// ConfigureDisplay allows CLI flags (--no-color, --ascii, --reduced-motion) to override env detection.
func (a *App) ConfigureDisplay(noColor, ascii, reducedMotion bool) {
	if noColor {
		a.noColor = true
	}
	if ascii {
		a.asciiMode = true
	}
	if reducedMotion {
		a.reducedMotion = true
	}
	a.rebuildTheme()
}

func (a *App) rebuildTheme() {
	a.theme = NewTheme(a.themePreset, a.noColor, a.asciiMode, a.reducedMotion)
	if a.asciiMode {
		a.spinner.Spinner = spinner.Line
	} else {
		a.spinner.Spinner = spinner.Dot
	}
	a.spinner.Style = a.theme.Accent
}

func (a *App) cycleTheme() tea.Cmd {
	a.themePreset = ThemePreset((int(a.themePreset) + 1) % len(allThemes))
	a.rebuildTheme()
	SaveThemePreset(a.themePreset)
	return a.setStatus("Theme: "+a.theme.Name, false)
}

func (a *App) openThemePicker() {
	a.themeBefore = a.themePreset
	a.themeCursor = int(a.themePreset)
	a.showThemePicker = true
}

func (a *App) openCommandPalette() {
	a.showPalette = true
	a.paletteInput.SetValue("")
	a.paletteInput.Focus()
	a.paletteCursor = 0
}

// SetProgram stores the tea.Program reference so OnFinish can send messages
func (a *App) SetProgram(p *tea.Program) {
	a.program.Store(p)
}

// Init starts the tick loop only if something needs periodic updates
func (a *App) Init() tea.Cmd {
	return a.syncLoops()
}

func tickCmd() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg {
		return tickMsg(t)
	})
}

func vizTickCmd() tea.Cmd {
	return tea.Tick(110*time.Millisecond, func(t time.Time) tea.Msg {
		return vizTickMsg(t)
	})
}

// ensureTick starts a single periodic tick loop if needed and not already running.
func (a *App) ensureTick() tea.Cmd {
	if !a.tickActive && a.needsTick() {
		a.tickActive = true
		return tickCmd()
	}
	return nil
}

func (a *App) ensureVizTick() tea.Cmd {
	if !a.vizTickActive && a.needsVizTick() {
		a.vizTickActive = true
		return vizTickCmd()
	}
	return nil
}

func (a *App) syncLoops() tea.Cmd {
	var cmds []tea.Cmd
	if cmd := a.ensureTick(); cmd != nil {
		cmds = append(cmds, cmd)
	}
	if cmd := a.ensureVizTick(); cmd != nil {
		cmds = append(cmds, cmd)
	}
	if a.isLoading() && !a.reducedMotion {
		cmds = append(cmds, a.spinner.Tick)
	}
	return tea.Batch(cmds...)
}

// setStatus sets a temporary status message and ensures the tick countdown is active.
func (a *App) setStatus(msg string, isError bool) tea.Cmd {
	a.statusMsg = msg
	a.statusIsError = isError
	a.statusTimer = 4
	return a.ensureTick()
}

// needsTick returns true if the app needs periodic 1-second tick updates.
func (a *App) needsTick() bool {
	if a.statusTimer > 0 {
		return true
	}
	if a.nowPlayingSong != nil && (a.pl.IsPlaying() || a.pl.IsPaused()) {
		return true
	}
	if a.isLoading() {
		return true
	}
	return false
}

func (a *App) needsVizTick() bool {
	return !a.reducedMotion && a.nowPlayingSong != nil && a.pl.IsPlaying()
}

func (a *App) isLoading() bool {
	return a.onlineLoading || a.recLoading || a.importLoading || a.spotifyAuthLoading
}

func (a *App) beginLoading() tea.Cmd {
	a.loadingSince = time.Now()
	var cmds []tea.Cmd
	if cmd := a.ensureTick(); cmd != nil {
		cmds = append(cmds, cmd)
	}
	if !a.reducedMotion {
		cmds = append(cmds, a.spinner.Tick)
	}
	return tea.Batch(cmds...)
}

// libraryViewSongs returns the library songs filtered by libFilterInput and sorted by libSort.
func (a *App) libraryViewSongs() []library.Song {
	q := strings.ToLower(strings.TrimSpace(a.libFilterInput.Value()))
	var list []library.Song
	if q == "" {
		list = make([]library.Song, len(a.lib.Songs))
		copy(list, a.lib.Songs)
	} else {
		list = make([]library.Song, 0, len(a.lib.Songs))
		for _, s := range a.lib.Songs {
			if strings.Contains(strings.ToLower(s.Title), q) ||
				strings.Contains(strings.ToLower(s.Artist), q) ||
				strings.Contains(strings.ToLower(s.Album), q) ||
				strings.Contains(strings.ToLower(s.Genre), q) {
				list = append(list, s)
			}
		}
	}

	switch a.libSort {
	case SortTitle:
		sort.SliceStable(list, func(i, j int) bool {
			return strings.ToLower(list[i].Title) < strings.ToLower(list[j].Title)
		})
	case SortArtist:
		sort.SliceStable(list, func(i, j int) bool {
			ai, aj := strings.ToLower(list[i].Artist), strings.ToLower(list[j].Artist)
			if ai == aj {
				return strings.ToLower(list[i].Title) < strings.ToLower(list[j].Title)
			}
			return ai < aj
		})
	case SortDuration:
		sort.SliceStable(list, func(i, j int) bool {
			return list[i].Duration > list[j].Duration
		})
	}
	return list
}

func (a *App) effectiveSize() (int, int) {
	w, h := a.width, a.height
	if w <= 0 {
		w = 104
	}
	if h <= 0 {
		h = 32
	}
	return w, h
}

func (a *App) isTooSmall() bool {
	if a.width == 0 && a.height == 0 {
		return false
	}
	return a.width < minTermWidth || a.height < minTermHeight
}

func (a *App) isWideLayout() bool {
	w, _ := a.effectiveSize()
	return w >= 86
}

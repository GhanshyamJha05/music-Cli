package ui

import (
	"context"
	"sync/atomic"
	"time"

	"github.com/GhanshyamJha05/music-Cli/internal/library"
	"github.com/GhanshyamJha05/music-Cli/internal/online"
	"github.com/GhanshyamJha05/music-Cli/internal/player"

	"github.com/charmbracelet/bubbles/textinput"
	tea "github.com/charmbracelet/bubbletea"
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

// tickMsg is sent every second to update the progress bar
type tickMsg time.Time

// App is the root bubbletea model
type App struct {
	screen     Screen
	prevScreen Screen
	lib        *library.Library
	pl         *player.Player

	// ── Per-screen cursors (never share a cursor across screens) ───────────
	libCursor         int
	searchCursor      int
	playlistCursor    int
	playlistDetCursor int
	onlineCursor      int
	recCursor         int // genre picker cursor
	addToPLCursor     int

	// currently viewed playlist (stored by ID to avoid stale slice pointers)
	activePlaylistID string

	// currently playing
	nowPlayingSong *library.Song
	queueSongs     []library.Song
	queueIndex     int
	loopMode       LoopMode

	// async generation counters to discard superseded background results
	playGen   uint64
	onlineGen uint64
	recGen    uint64
	importGen uint64
	tickActive bool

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

	// status messages
	statusMsg     string
	statusIsError bool
	statusTimer   int

	// terminal size
	width  int
	height int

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
	lib, loadErr := library.Load()
	if loadErr != nil {
		lib = &library.Library{}
	}
	pl := player.Get()

	// Search input
	si := textinput.New()
	si.Placeholder = "Search songs, artists, albums..."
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
	oi.Placeholder = "Search YouTube..."
	oi.CharLimit = 120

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
	}

	// When current track finishes, auto-advance queue via event-driven message
	pl.OnFinish = func() {
		if p := app.program.Load(); p != nil {
			p.Send(songFinishedMsg{})
		}
	}

	if loadErr != nil {
		app.setStatus("Warning: could not load library: "+loadErr.Error(), true)
	}

	return app
}

// SetProgram stores the tea.Program reference so OnFinish can send messages
func (a *App) SetProgram(p *tea.Program) {
	a.program.Store(p)
}

// Init starts the tick loop only if something needs periodic updates
func (a *App) Init() tea.Cmd {
	return a.ensureTick()
}

func tickCmd() tea.Cmd {
	return tea.Tick(time.Second, func(t time.Time) tea.Msg {
		return tickMsg(t)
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

// setStatus sets a temporary status message and ensures the tick countdown is active.
func (a *App) setStatus(msg string, isError bool) tea.Cmd {
	a.statusMsg = msg
	a.statusIsError = isError
	a.statusTimer = 4
	return a.ensureTick()
}

// needsTick returns true if the app needs periodic tick updates
func (a *App) needsTick() bool {
	if a.statusTimer > 0 {
		return true
	}
	if a.nowPlayingSong != nil && (a.pl.IsPlaying() || a.pl.IsPaused()) {
		return true
	}
	return false
}

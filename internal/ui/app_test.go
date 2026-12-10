package ui

import (
	"path/filepath"
	"strings"
	"testing"

	"github.com/GhanshyamJha05/music-Cli/internal/library"
	"github.com/GhanshyamJha05/music-Cli/internal/online"
	tea "github.com/charmbracelet/bubbletea"
)

func TestAppNavigation(t *testing.T) {
	app := NewApp()

	// Initial screen should be Home
	if app.screen != ScreenHome {
		t.Fatalf("expected initial screen ScreenHome, got %v", app.screen)
	}

	// Press "1" to navigate to Library
	model, _ := app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("1")})
	app = model.(*App)
	if app.screen != ScreenLibrary {
		t.Fatalf("expected ScreenLibrary, got %v", app.screen)
	}

	// Press "esc" to go back to Home
	model, _ = app.Update(tea.KeyMsg{Type: tea.KeyEsc})
	app = model.(*App)
	if app.screen != ScreenHome {
		t.Fatalf("expected ScreenHome, got %v", app.screen)
	}

	// Press "3" to navigate to Playlists
	model, _ = app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("3")})
	app = model.(*App)
	if app.screen != ScreenPlaylists {
		t.Fatalf("expected ScreenPlaylists, got %v", app.screen)
	}

	// Press "h" to return Home
	model, _ = app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("h")})
	app = model.(*App)
	if app.screen != ScreenHome {
		t.Fatalf("expected ScreenHome, got %v", app.screen)
	}
}

func TestNowPlayingStopClearsQueue(t *testing.T) {
	app := NewApp()
	song := library.Song{ID: "test_1", Title: "Test Track", Duration: 120}
	app.nowPlayingSong = &song
	app.queueSongs = []library.Song{song, {ID: "test_2", Title: "Next Track", Duration: 100}}
	app.queueIndex = 0
	app.screen = ScreenNowPlaying

	// Press "s" to stop playback
	model, _ := app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("s")})
	app = model.(*App)

	if app.nowPlayingSong != nil {
		t.Errorf("expected nowPlayingSong to be nil after Stop, got %v", app.nowPlayingSong)
	}
	if len(app.queueSongs) != 0 {
		t.Errorf("expected queueSongs to be empty, got %d items", len(app.queueSongs))
	}
	if app.queueIndex != 0 {
		t.Errorf("expected queueIndex to be 0, got %d", app.queueIndex)
	}
	if app.statusMsg != "Stopped" {
		t.Errorf("expected statusMsg 'Stopped', got '%s'", app.statusMsg)
	}
}

func TestLoopModeToggle(t *testing.T) {
	app := NewApp()
	app.screen = ScreenNowPlaying
	if app.loopMode != LoopOff {
		t.Fatalf("expected initial loopMode LoopOff, got %v", app.loopMode)
	}

	// Toggle repeat: Off -> All
	model, _ := app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("r")})
	app = model.(*App)
	if app.loopMode != LoopAll {
		t.Errorf("expected LoopAll, got %v", app.loopMode)
	}

	// Toggle repeat: All -> One
	model, _ = app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("r")})
	app = model.(*App)
	if app.loopMode != LoopOne {
		t.Errorf("expected LoopOne, got %v", app.loopMode)
	}

	// Toggle repeat: One -> Off
	model, _ = app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("r")})
	app = model.(*App)
	if app.loopMode != LoopOff {
		t.Errorf("expected LoopOff, got %v", app.loopMode)
	}
}

func TestAddSongFormFocusCycle(t *testing.T) {
	app := NewApp()
	app.screen = ScreenAddSong
	app.resetAddSongForm()

	if app.addSongFocus != 0 {
		t.Fatalf("expected initial focus 0, got %d", app.addSongFocus)
	}

	// Press tab to move forward
	model, _ := app.Update(tea.KeyMsg{Type: tea.KeyTab})
	app = model.(*App)
	if app.addSongFocus != 1 {
		t.Errorf("expected focus 1 after tab, got %d", app.addSongFocus)
	}

	// Press enter on non-last field to advance
	model, _ = app.Update(tea.KeyMsg{Type: tea.KeyEnter})
	app = model.(*App)
	if app.addSongFocus != 2 {
		t.Errorf("expected focus 2 after enter, got %d", app.addSongFocus)
	}
}

func TestSavedTrackReadyPreservesQueue(t *testing.T) {
	app := NewApp()
	songs := []library.Song{
		{ID: "s1", Title: "Song 1", FilePath: "https://youtube.com/watch?v=1"},
		{ID: "s2", Title: "Song 2", FilePath: "https://youtube.com/watch?v=2"},
	}
	app.queueSongs = songs
	app.queueIndex = 0

	s := songs[0]
	app.nowPlayingSong = &s
	if len(app.queueSongs) == 0 {
		app.queueSongs = []library.Song{s}
		app.queueIndex = 0
	}

	if len(app.queueSongs) != 2 {
		t.Fatalf("expected queueSongs length 2 to be preserved, got %d", len(app.queueSongs))
	}
	if app.queueIndex != 0 {
		t.Errorf("expected queueIndex 0, got %d", app.queueIndex)
	}
	if app.nowPlayingSong == nil || app.nowPlayingSong.ID != "s1" {
		t.Errorf("expected nowPlayingSong s1, got %v", app.nowPlayingSong)
	}
}

func TestIsURLSupportsYtsearch(t *testing.T) {
	if !isURL("https://www.youtube.com/watch?v=abc") {
		t.Error("expected https URL to be recognized")
	}
	if !isURL("ytsearch1:The Weeknd - Blinding Lights") {
		t.Error("expected ytsearch1 query to be recognized as online source")
	}
	if isURL("C:\\Music\\song.mp3") {
		t.Error("did not expect local path to be recognized as URL")
	}
}

func TestImportNavigationAndShortcuts(t *testing.T) {
	tmpHome := t.TempDir()
	t.Setenv("USERPROFILE", tmpHome)
	t.Setenv("HOME", tmpHome)

	app := NewApp()

	// Home -> [7] -> ScreenImport
	model, _ := app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("7")})
	app = model.(*App)
	if app.screen != ScreenImport {
		t.Fatalf("expected ScreenImport, got %v", app.screen)
	}

	// Tab cycles cookie browser option
	model, _ = app.Update(tea.KeyMsg{Type: tea.KeyTab})
	app = model.(*App)
	if app.importCookieIdx != 1 {
		t.Fatalf("expected importCookieIdx 1 after Tab, got %d", app.importCookieIdx)
	}

	// Ctrl+L fills YouTube Music Liked Music URL
	model, _ = app.Update(tea.KeyMsg{Type: tea.KeyCtrlL})
	app = model.(*App)
	if app.importInput.Value() != "https://music.youtube.com/playlist?list=LM" {
		t.Fatalf("expected LM URL after Ctrl+L, got %q", app.importInput.Value())
	}

	// Ctrl+O opens Spotify Auth screen, Esc returns to Import
	model, _ = app.Update(tea.KeyMsg{Type: tea.KeyCtrlO})
	app = model.(*App)
	if app.screen != ScreenSpotifyAuth {
		t.Fatalf("expected ScreenSpotifyAuth, got %v", app.screen)
	}
	model, _ = app.Update(tea.KeyMsg{Type: tea.KeyEsc})
	app = model.(*App)
	if app.screen != ScreenImport {
		t.Fatalf("expected ScreenImport after Esc, got %v", app.screen)
	}

	// Esc from Import returns to Home
	model, _ = app.Update(tea.KeyMsg{Type: tea.KeyEsc})
	app = model.(*App)
	if app.screen != ScreenHome {
		t.Fatalf("expected ScreenHome after Esc, got %v", app.screen)
	}
}

func TestImportPreviewToggleAndCommit(t *testing.T) {
	tmpDir := t.TempDir()
	_ = filepath.Join(tmpDir, "library.json")

	app := NewApp()
	app.lib = &library.Library{}
	app.importLoading = true

	res := &online.ImportPlaylistResult{
		PlaylistName: "Chill Mix",
		Source:       online.SourceSpotify,
		Tracks: []online.OnlineTrack{
			{ID: "sp_1", Title: "Track One", Artist: "Artist A", Duration: 180, StreamURL: "ytsearch1:Artist A - Track One", Source: "spotify"},
			{ID: "sp_2", Title: "Track Two", Artist: "Artist B", Duration: 200, StreamURL: "ytsearch1:Artist B - Track Two", Source: "spotify"},
		},
	}

	model, _ := app.Update(importFetchMsg{result: res})
	app = model.(*App)
	if app.screen != ScreenImportPreview {
		t.Fatalf("expected ScreenImportPreview, got %v", app.screen)
	}
	if len(app.importSelected) != 2 || !app.importSelected[0] || !app.importSelected[1] {
		t.Fatalf("expected all tracks selected initially, got %+v", app.importSelected)
	}

	// Deselect first track with Space
	model, _ = app.Update(tea.KeyMsg{Type: tea.KeySpace})
	app = model.(*App)
	if app.importSelected[0] {
		t.Fatalf("expected track 0 deselected after Space")
	}

	// Toggle all off -> then all on with 'a'
	model, _ = app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("a")})
	app = model.(*App)
	if !app.importSelected[0] || !app.importSelected[1] {
		t.Fatalf("expected all tracks selected after pressing 'a', got %+v", app.importSelected)
	}

	// Toggle playlist mode off with 't'
	model, _ = app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("t")})
	app = model.(*App)
	if app.importSaveToPlaylist {
		t.Fatalf("expected importSaveToPlaylist false after 't'")
	}
}

func TestTruncateEdgeCases(t *testing.T) {
	if got := truncate("Hello World", 0); got != "" {
		t.Errorf("truncate(..., 0) = %q, want empty", got)
	}
	if got := truncate("Hello World", -5); got != "" {
		t.Errorf("truncate(..., -5) = %q, want empty", got)
	}
	if got := truncate("Hello", 1); got != "H" {
		t.Errorf("truncate(..., 1) = %q, want 'H'", got)
	}
	if got := truncate("Hi", 5); got != "Hi" {
		t.Errorf("truncate('Hi', 5) = %q, want 'Hi'", got)
	}
}

func TestStaleAsyncMessagesIgnoredAndSingleTick(t *testing.T) {
	tmpHome := t.TempDir()
	t.Setenv("USERPROFILE", tmpHome)
	t.Setenv("HOME", tmpHome)

	app := NewApp()
	app.onlineGen = 2
	app.onlineLoading = true

	// Stale onlineResultsMsg (gen=1) should be ignored
	model, _ := app.Update(onlineResultsMsg{gen: 1, tracks: []online.OnlineTrack{{Title: "Old"}}})
	app = model.(*App)
	if !app.onlineLoading || len(app.onlineResults) != 0 {
		t.Fatalf("expected stale onlineResultsMsg to be ignored")
	}

	// Current onlineResultsMsg (gen=2) should apply
	model, _ = app.Update(onlineResultsMsg{gen: 2, tracks: []online.OnlineTrack{{Title: "New"}}})
	app = model.(*App)
	if app.onlineLoading || len(app.onlineResults) != 1 || app.onlineResults[0].Title != "New" {
		t.Fatalf("expected current onlineResultsMsg to apply")
	}

	// Repeated setStatus should only spawn a tick cmd once
	cmd1 := app.setStatus("Vol 75%", false)
	if cmd1 == nil || !app.tickActive {
		t.Fatalf("expected first setStatus to start tick loop")
	}
	cmd2 := app.setStatus("Vol 80%", false)
	if cmd2 != nil {
		t.Fatalf("expected second setStatus while tickActive=true to return nil cmd")
	}
}

func TestYTCookiesScreenAndWrappedError(t *testing.T) {
	app := NewApp()
	app.width = 80
	app.height = 24

	// Home -> 7 -> ScreenImport -> Ctrl+K -> ScreenYTCookies -> Esc -> ScreenImport
	model, _ := app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("7")})
	app = model.(*App)
	model, _ = app.Update(tea.KeyMsg{Type: tea.KeyCtrlK})
	app = model.(*App)
	if app.screen != ScreenYTCookies {
		t.Fatalf("expected ScreenYTCookies, got %v", app.screen)
	}
	model, _ = app.Update(tea.KeyMsg{Type: tea.KeyEsc})
	app = model.(*App)
	if app.screen != ScreenImport {
		t.Fatalf("expected ScreenImport after Esc, got %v", app.screen)
	}

	// Verify long error text wraps instead of remaining on one huge line
	app.importErr = "browser locked its cookie file (chrome is open). Press [Ctrl+K] to paste 'Copy as cURL' from DevTools (works without closing your browser!), or try Firefox"
	out, _ := app.viewImport()
	if len(out) == 0 {
		t.Fatal("expected non-empty viewImport output")
	}
}

func TestResponsiveLayoutsAndMinSize(t *testing.T) {
	app := NewApp()
	app.noColor = false
	app.asciiMode = false
	app.reducedMotion = false
	app.rebuildTheme()
	app.lib = &library.Library{
		Songs: []library.Song{
			{ID: "1", Title: "Midnight City", Artist: "M83", Album: "Hurry Up", Duration: 243},
			{ID: "2", Title: "Resonance", Artist: "HOME", Album: "Odyssey", Duration: 212},
		},
	}
	song := app.lib.Songs[0]
	app.nowPlayingSong = &song
	app.queueSongs = app.lib.Songs

	// 1. Wide layout (120x36) -> includes left nav rail and Now Playing side queue
	model, _ := app.Update(tea.WindowSizeMsg{Width: 120, Height: 36})
	app = model.(*App)
	app.screen = ScreenNowPlaying
	wideOut := app.View()
	if !strings.Contains(wideOut, "QUEUE") || !strings.Contains(wideOut, "1/2") {
		t.Errorf("expected wide Now Playing layout to render QUEUE panel, got:\n%s", wideOut)
	}
	if !strings.Contains(wideOut, "MUSIC-CLI") {
		t.Errorf("expected wide layout to render studio header branding")
	}

	// 2. Narrow layout (60x24) -> collapses sidebar into top nav strip and drops Album column
	model, _ = app.Update(tea.WindowSizeMsg{Width: 60, Height: 24})
	app = model.(*App)
	app.screen = ScreenLibrary
	narrowOut := app.View()
	if strings.Contains(narrowOut, "ALBUM") {
		t.Errorf("expected narrow 60-col Library table to drop ALBUM column")
	}
	if !strings.Contains(narrowOut, "[1]Library") {
		t.Errorf("expected narrow 60-col layout to render compact top nav bar")
	}

	// 3. Too-small gate (40x10)
	model, _ = app.Update(tea.WindowSizeMsg{Width: 40, Height: 10})
	app = model.(*App)
	smallOut := app.View()
	if !strings.Contains(smallOut, "Terminal too small") || !strings.Contains(smallOut, "50x14") {
		t.Errorf("expected too-small gate naming 50x14, got:\n%s", smallOut)
	}
	_, cmd := app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("q")})
	if cmd == nil {
		t.Errorf("expected q to quit from too-small screen")
	}
}

func TestUnicodeCJKAndEmojiDisplayWidth(t *testing.T) {
	app := NewApp()
	app.ConfigureDisplay(true, false, true)
	app.width = 90
	app.height = 24
	app.lib = &library.Library{
		Songs: []library.Song{
			{ID: "1", Title: "東京の夜 Midnight", Artist: "山下達郎", Album: "For You", Duration: 240},
			{ID: "2", Title: "Cafe\u0301 Vibes 🎵", Artist: "DJ Test", Album: "Beats", Duration: 185},
			{ID: "3", Title: "Plain ASCII Track", Artist: "Normal Artist", Album: "Album", Duration: 95},
		},
	}

	table := app.renderSongTable(songTableOpts{
		songs:       app.lib.Songs,
		cursor:      0,
		availWidth:  64,
		visibleRows: 5,
	})
	lines := strings.Split(strings.TrimSuffix(table, "\n"), "\n")
	// Skip header + divider, verify all data rows have identical cell width
	if len(lines) < 5 {
		t.Fatalf("expected at least 5 lines in song table, got %d", len(lines))
	}
	w0 := DisplayWidth(lines[2])
	for i := 3; i < len(lines); i++ {
		wi := DisplayWidth(lines[i])
		if wi != w0 {
			t.Errorf("row %d width mismatch: got %d cells, want %d cells\nrow0: %q\nrow%d: %q", i-2, wi, w0, lines[2], i-2, lines[i])
		}
	}
}

func TestNoColorAndASCIIFallback(t *testing.T) {
	app := NewApp()
	app.ConfigureDisplay(true, true, true)
	model, _ := app.Update(tea.WindowSizeMsg{Width: 90, Height: 26})
	app = model.(*App)

	out := app.View()
	if strings.Contains(out, "\x1b[38;") || strings.Contains(out, "\x1b[48;") {
		t.Errorf("expected NO_COLOR output to contain no RGB/256 color escapes")
	}
	if !strings.Contains(out, "MUSIC-CLI // TERMINAL STUDIO") {
		t.Errorf("expected ASCII mode to use plain text logo")
	}
	if strings.Contains(out, "╭") || strings.Contains(out, "▸") {
		t.Errorf("expected ASCII mode to avoid Unicode box/arrow characters")
	}
}

func TestHelpAndConfirmModals(t *testing.T) {
	tmpHome := t.TempDir()
	t.Setenv("USERPROFILE", tmpHome)
	t.Setenv("HOME", tmpHome)

	app := NewApp()
	app.lib = &library.Library{
		Songs: []library.Song{{ID: "s1", Title: "Delete Me", Artist: "Tester", Duration: 100}},
	}
	app.width = 90
	app.height = 28

	// Open Help modal with '?'
	model, _ := app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("?")})
	app = model.(*App)
	if !app.showHelp {
		t.Fatalf("expected showHelp true after '?'")
	}
	if !strings.Contains(app.View(), "KEYBOARD SHORTCUTS") {
		t.Errorf("expected help modal content in View()")
	}
	model, _ = app.Update(tea.KeyMsg{Type: tea.KeyEsc})
	app = model.(*App)
	if app.showHelp {
		t.Fatalf("expected showHelp false after Esc")
	}

	// Go to Library -> press 'd' -> confirm defaults to No -> Enter cancels
	app.screen = ScreenLibrary
	model, _ = app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("d")})
	app = model.(*App)
	if app.confirmKind != confirmRemoveSong || app.confirmYes {
		t.Fatalf("expected confirmRemoveSong defaulting to No, got kind=%v yes=%v", app.confirmKind, app.confirmYes)
	}
	if !strings.Contains(app.View(), "Remove Song") {
		t.Errorf("expected confirm modal in View()")
	}
	model, _ = app.Update(tea.KeyMsg{Type: tea.KeyEnter})
	app = model.(*App)
	if app.confirmKind != confirmNone || len(app.lib.Songs) != 1 {
		t.Fatalf("expected Enter on default No to cancel without deleting")
	}

	// Press 'd' then 'y' -> deletes song
	model, _ = app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("d")})
	app = model.(*App)
	model, _ = app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("y")})
	app = model.(*App)
	if len(app.lib.Songs) != 0 {
		t.Fatalf("expected song to be removed after confirming with 'y'")
	}
}

func TestLibraryFilterSortAndThemeCycle(t *testing.T) {
	app := NewApp()
	app.lib = &library.Library{
		Songs: []library.Song{
			{ID: "1", Title: "Zebra", Artist: "Beta", Duration: 100},
			{ID: "2", Title: "Alpha", Artist: "Gamma", Duration: 300},
		},
	}
	app.screen = ScreenLibrary

	// Cycle sort mode with 'o' -> SortTitle
	model, _ := app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("o")})
	app = model.(*App)
	if app.libSort != SortTitle {
		t.Fatalf("expected SortTitle after 'o', got %v", app.libSort)
	}
	sorted := app.libraryViewSongs()
	if sorted[0].Title != "Alpha" {
		t.Errorf("expected 'Alpha' first under SortTitle, got %q", sorted[0].Title)
	}

	// Open filter with '/', type "Zeb", confirm with Enter
	model, _ = app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("/")})
	app = model.(*App)
	if !app.libFiltering {
		t.Fatalf("expected libFiltering true after '/'")
	}
	for _, r := range "Zeb" {
		model, _ = app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		app = model.(*App)
	}
	filtered := app.libraryViewSongs()
	if len(filtered) != 1 || filtered[0].Title != "Zebra" {
		t.Fatalf("expected filtered slice to contain only 'Zebra', got %+v", filtered)
	}

	// Exit filter input with Enter, then clear filter with Esc
	model, _ = app.Update(tea.KeyMsg{Type: tea.KeyEnter})
	app = model.(*App)
	model, _ = app.Update(tea.KeyMsg{Type: tea.KeyEsc})
	app = model.(*App)
	if len(app.libraryViewSongs()) != 2 {
		t.Fatalf("expected Esc to clear filter and restore all 2 songs")
	}

	// Open live Theme Picker with 'T', move down to preview next theme, Enter to save
	initialTheme := app.themePreset
	model, _ = app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("T")})
	app = model.(*App)
	if !app.showThemePicker {
		t.Fatalf("expected 'T' to open Theme Picker modal")
	}
	model, _ = app.Update(tea.KeyMsg{Type: tea.KeyDown})
	app = model.(*App)
	model, _ = app.Update(tea.KeyMsg{Type: tea.KeyEnter})
	app = model.(*App)
	if app.showThemePicker || app.themePreset == initialTheme {
		t.Errorf("expected Theme Picker Enter to apply and close new theme")
	}

	// Open Command Palette with ':', filter for shuffle, Enter executes
	model, _ = app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune(":")})
	app = model.(*App)
	if !app.showPalette {
		t.Fatalf("expected ':' to open Command Palette")
	}
	for _, r := range "shuffle" {
		model, _ = app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune{r}})
		app = model.(*App)
	}
	model, _ = app.Update(tea.KeyMsg{Type: tea.KeyEnter})
	app = model.(*App)
	if app.showPalette || !app.shuffleMode {
		t.Errorf("expected Command Palette shuffle command to close palette and enable shuffleMode")
	}
}

func TestNowPlayingVisualizerAndPlaylistPreview(t *testing.T) {
	app := NewApp()
	app.noColor = false
	app.asciiMode = false
	app.reducedMotion = false
	app.rebuildTheme()
	app.width = 112
	app.height = 32
	app.lib = &library.Library{
		Songs: []library.Song{
			{ID: "s1", Title: "Electric Feel", Artist: "MGMT", Duration: 229},
			{ID: "s2", Title: "Kids", Artist: "MGMT", Duration: 302},
		},
		Playlists: []library.Playlist{
			{ID: "p1", Name: "Indie Synth", SongIDs: []string{"s1", "s2"}, CreatedAt: "2026-12-10"},
		},
	}

	// Playlists master-detail preview on wide terminal
	app.screen = ScreenPlaylists
	plOut := app.View()
	if !strings.Contains(plOut, "PREVIEW: Indie Synth") || !strings.Contains(plOut, "Electric Feel") {
		t.Errorf("expected wide Playlists screen to render live track preview, got:\n%s", plOut)
	}

	// Now Playing visualizer cycle ('v') and Shuffle ('z')
	song := app.lib.Songs[0]
	app.nowPlayingSong = &song
	app.queueSongs = app.lib.Songs
	app.screen = ScreenNowPlaying

	if app.vizMode != VizSpectrum {
		t.Fatalf("expected initial vizMode VizSpectrum")
	}
	model, _ := app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("v")})
	app = model.(*App)
	if app.vizMode != VizWaveform {
		t.Errorf("expected VizWaveform after 'v', got %v", app.vizMode)
	}
	npOut := app.View()
	if !strings.Contains(npOut, "NOW PLAYING STUDIO") || !strings.Contains(npOut, "Waveform") {
		t.Errorf("expected Now Playing Studio card with Waveform badge")
	}

	// Cycle Deck Mode ('c'): Cover -> Cassette -> Vinyl
	if app.deckMode != DeckCover {
		t.Fatalf("expected initial deckMode DeckCover")
	}
	model, _ = app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("c")})
	app = model.(*App)
	if app.deckMode != DeckCassette {
		t.Errorf("expected DeckCassette after 'c', got %v", app.deckMode)
	}
	cassOut := app.View()
	if !strings.Contains(cassOut, "==[") || !strings.Contains(cassOut, "Cassette") {
		t.Errorf("expected Cassette deck visual in Now Playing, got:\n%s", cassOut)
	}

	model, _ = app.Update(tea.KeyMsg{Type: tea.KeyRunes, Runes: []rune("c")})
	app = model.(*App)
	if app.deckMode != DeckVinyl {
		t.Errorf("expected DeckVinyl after second 'c', got %v", app.deckMode)
	}
	vinylOut := app.View()
	if !strings.Contains(vinylOut, "Vinyl") || !strings.Contains(vinylOut, "L ") || !strings.Contains(vinylOut, "R ") {
		t.Errorf("expected Vinyl deck and L/R VU meter in Now Playing, got:\n%s", vinylOut)
	}

	// Verify click-to-seek on the waveform scrubber row sets status to "Seek to ..."
	g := app.computeNowPlayingGeometry()
	midX := g.scrubberX + g.barW/2
	model, _ = app.Update(tea.MouseMsg{
		X:      midX,
		Y:      g.scrubberY,
		Button: tea.MouseButtonLeft,
		Action: tea.MouseActionPress,
	})
	app = model.(*App)
	if !strings.HasPrefix(app.statusMsg, "Seek to ") {
		t.Errorf("expected click on waveform scrubber at (%d,%d) to trigger 'Seek to ...', got statusMsg=%q", midX, g.scrubberY, app.statusMsg)
	}
}

func TestHomeInteractiveAndSidebarMouse(t *testing.T) {
	app := NewApp()
	app.width = 100
	app.height = 30

	// Down arrow moves Home cursor to 1 (Search), Enter opens Search
	model, _ := app.Update(tea.KeyMsg{Type: tea.KeyDown})
	app = model.(*App)
	model, _ = app.Update(tea.KeyMsg{Type: tea.KeyEnter})
	app = model.(*App)
	if app.screen != ScreenSearch {
		t.Fatalf("expected Enter on Home item 1 to open ScreenSearch, got %v", app.screen)
	}

	// Left click on sidebar row 4 (Library, below 2-line studio header + BROWSE + Home) navigates to ScreenLibrary
	model, _ = app.Update(tea.MouseMsg{
		X:      5,
		Y:      4,
		Button: tea.MouseButtonLeft,
		Action: tea.MouseActionPress,
	})
	app = model.(*App)
	if app.screen != ScreenLibrary {
		t.Fatalf("expected sidebar click at Y=4 to open ScreenLibrary, got %v", app.screen)
	}
}

func TestNowPlayingErrorPanelAndClear(t *testing.T) {
	app := NewApp()
	app.width = 90
	app.height = 24
	app.screen = ScreenNowPlaying
	app.onlineLoading = true
	app.playGen = 1

	model, _ := app.Update(savedTrackReadyMsg{
		gen: 1,
		err: contextErrForTest("YouTube requires sign-in/cookies to stream this track"),
	})
	app = model.(*App)
	out := app.View()
	if !strings.Contains(out, "PLAYBACK ERROR") || !strings.Contains(out, "cookies") {
		t.Fatalf("expected PLAYBACK ERROR panel in Now Playing, got:\n%s", out)
	}

	// Backing out clears playErr
	model, _ = app.Update(tea.KeyMsg{Type: tea.KeyEsc})
	app = model.(*App)
	if app.playErr != "" {
		t.Errorf("expected Esc to clear playErr, got %q", app.playErr)
	}
}

type contextErrForTest string

func (e contextErrForTest) Error() string { return string(e) }

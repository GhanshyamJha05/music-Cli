package ui

import (
	"context"
	"fmt"
	"math"
	"math/rand"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"time"

	"github.com/GhanshyamJha05/music-Cli/internal/library"
	"github.com/GhanshyamJha05/music-Cli/internal/online"
	"github.com/charmbracelet/bubbles/spinner"
	tea "github.com/charmbracelet/bubbletea"
)

// ── Async messages ────────────────────────────────────────────────────────────

type onlineResultsMsg struct {
	gen    uint64
	tracks []online.OnlineTrack
	err    error
}

type onlinePlayReadyMsg struct {
	gen      uint64
	tempPath string
	track    online.OnlineTrack
	err      error
}

type recResultsMsg struct {
	gen    uint64
	tracks []online.OnlineTrack
	err    error
}

type songFinishedMsg struct{}

type savedTrackReadyMsg struct {
	gen      uint64
	tempPath string
	song     library.Song
	err      error
}

type importFetchMsg struct {
	gen    uint64
	result *online.ImportPlaylistResult
	err    error
}

type spotifyAuthDoneMsg struct {
	err error
}

func (a *App) Update(msg tea.Msg) (tea.Model, tea.Cmd) {
	switch msg := msg.(type) {

	case tickMsg:
		if a.statusTimer > 0 {
			a.statusTimer--
			if a.statusTimer == 0 {
				a.statusMsg = ""
			}
		}
		if a.needsTick() {
			a.tickActive = true
			return a, tickCmd()
		}
		a.tickActive = false
		return a, nil

	case vizTickMsg:
		if a.needsVizTick() {
			a.vizFrame++
			a.vizTickActive = true
			return a, vizTickCmd()
		}
		a.vizTickActive = false
		return a, nil

	case spinner.TickMsg:
		if a.isLoading() && !a.reducedMotion {
			var cmd tea.Cmd
			a.spinner, cmd = a.spinner.Update(msg)
			return a, cmd
		}
		return a, nil

	case songFinishedMsg:
		cmd := a.advanceQueue()
		return a, tea.Batch(cmd, a.syncLoops())

	case savedTrackReadyMsg:
		if msg.gen != a.playGen {
			return a, nil
		}
		a.onlineLoading = false
		a.recLoading = false
		if msg.err != nil {
			a.nowPlayingSong = nil
			a.playErr = msg.err.Error()
			return a, a.setStatus("Download error: "+msg.err.Error(), true)
		}
		if err := a.pl.PlayCachedFile(msg.tempPath); err != nil {
			a.nowPlayingSong = nil
			a.playErr = err.Error()
			return a, a.setStatus("Playback error: "+err.Error(), true)
		}
		a.playErr = ""
		s := msg.song
		a.nowPlayingSong = &s
		if len(a.queueSongs) == 0 {
			a.queueSongs = []library.Song{s}
			a.queueIndex = 0
		}
		a.queueCursor = a.queueIndex
		a.screen = ScreenNowPlaying
		a.prefetchNextTrack()
		return a, a.syncLoops()

	case tea.WindowSizeMsg:
		a.width = msg.Width
		a.height = msg.Height
		mainW, _ := a.mainContentSize()
		inputW := clampInt(mainW-6, 20, 70)
		a.libFilterInput.Width = inputW
		a.paletteInput.Width = clampInt(mainW-10, 20, 56)
		a.searchInput.Width = inputW
		a.onlineInput.Width = inputW
		a.importInput.Width = inputW
		a.createPLInput.Width = inputW
		a.importPLNameInput.Width = minInt(40, inputW)
		a.spotifyClientIDInput.Width = inputW
		a.ytCookiesInput.Width = inputW
		for i := range a.addSongFields {
			a.addSongFields[i].Width = inputW
		}
		return a, nil

	case onlineResultsMsg:
		if msg.gen != a.onlineGen {
			return a, nil
		}
		a.onlineLoading = false
		if msg.err != nil {
			a.onlineErr = msg.err.Error()
		} else {
			a.onlineErr = ""
			a.onlineResults = msg.tracks
			a.onlineCursor = 0
		}
		return a, nil

	case recResultsMsg:
		if msg.gen != a.recGen {
			return a, nil
		}
		a.recLoading = false
		if msg.err != nil {
			a.recErr = msg.err.Error()
		} else {
			a.recErr = ""
			a.recResults = msg.tracks
			a.recResCursor = 0
		}
		return a, nil

	case onlinePlayReadyMsg:
		if msg.gen != a.playGen {
			return a, nil
		}
		a.onlineLoading = false
		a.recLoading = false
		if msg.err != nil {
			a.nowPlayingSong = nil
			a.playErr = msg.err.Error()
			return a, a.setStatus("Play error: "+msg.err.Error(), true)
		}
		if err := a.pl.PlayCachedFile(msg.tempPath); err != nil {
			a.nowPlayingSong = nil
			a.playErr = err.Error()
			return a, a.setStatus("Play error: "+err.Error(), true)
		}
		a.playErr = ""
		s := online.TrackToSong(msg.track)
		a.nowPlayingSong = &s
		a.queueSongs = []library.Song{s}
		a.origQueueSongs = []library.Song{s}
		a.queueIndex = 0
		a.queueCursor = 0
		a.screen = ScreenNowPlaying
		return a, a.syncLoops()

	case importFetchMsg:
		if !a.importLoading || msg.gen != a.importGen {
			return a, nil
		}
		a.importLoading = false
		if msg.err != nil {
			a.importErr = msg.err.Error()
			a.importInput.Focus()
			return a, nil
		}
		a.populateImportPreview(msg.result)
		return a, nil

	case spotifyAuthDoneMsg:
		a.spotifyAuthLoading = false
		a.spotifyAuthCancel = nil
		if msg.err != nil {
			a.spotifyAuthErr = msg.err.Error()
			return a, nil
		}
		a.spotifyAuthErr = ""
		a.screen = ScreenImport
		a.importInput.Focus()
		return a, a.setStatus("Spotify connected! Paste Liked Songs or playlist URL", false)

	case tea.MouseMsg:
		return a.handleMouse(msg)

	case tea.KeyMsg:
		return a.handleKey(msg)
	}
	return a, nil
}

func (a *App) handleMouse(msg tea.MouseMsg) (tea.Model, tea.Cmd) {
	if a.isTooSmall() || a.showHelp || a.showThemePicker || a.showPalette || a.confirmKind != confirmNone {
		return a, nil
	}
	if msg.Action != tea.MouseActionPress {
		return a, nil
	}

	switch msg.Button {
	case tea.MouseButtonWheelUp:
		return a.handleScrollStep(-1)
	case tea.MouseButtonWheelDown:
		return a.handleScrollStep(1)
	case tea.MouseButtonLeft:
		// Sidebar clicks on wide layout (header takes rows 0..1; nav rail starts at Y=2)
		if a.isWideLayout() && msg.X < sidebarWidth {
			var navTarget *navEntry
			switch msg.Y {
			case 3, 4, 5, 6:
				navTarget = &primaryNav[msg.Y-3]
			case 9, 10, 11, 12:
				navTarget = &primaryNav[msg.Y-5]
			case 15:
				navTarget = &primaryNav[8]
			}
			if navTarget != nil {
				return a.navigateByKey(navTarget.key)
			}
		}
		// Click-to-seek on Now Playing waveform scrubber
		if a.screen == ScreenNowPlaying && a.nowPlayingSong != nil && a.nowPlayingSong.Duration > 0 {
			g := a.computeNowPlayingGeometry()
			if msg.Y == g.scrubberY && msg.X >= g.scrubberX && msg.X < g.scrubberX+g.barW {
				ratio := float64(msg.X-g.scrubberX) / float64(maxInt(1, g.barW-1))
				if ratio < 0 {
					ratio = 0
				}
				if ratio > 1 {
					ratio = 1
				}
				targetSec := int(math.Round(ratio * float64(a.nowPlayingSong.Duration)))
				a.pl.SeekTo(time.Duration(targetSec) * time.Second)
				return a, a.setStatus("Seek to "+library.FormatDuration(targetSec), false)
			}
		}
	}
	return a, nil
}

func (a *App) handleScrollStep(delta int) (tea.Model, tea.Cmd) {
	switch a.screen {
	case ScreenHome:
		a.homeCursor = clampCursor(a.homeCursor+delta, len(homeMenuItems))
	case ScreenLibrary:
		songs := a.libraryViewSongs()
		a.libCursor = clampCursor(a.libCursor+delta, len(songs))
	case ScreenSearch:
		a.searchCursor = clampCursor(a.searchCursor+delta, len(a.searchResults))
	case ScreenPlaylists:
		a.playlistCursor = clampCursor(a.playlistCursor+delta, len(a.lib.Playlists))
	case ScreenPlaylistDetail:
		songs := a.lib.GetPlaylistSongs(a.activePlaylistID)
		a.playlistDetCursor = clampCursor(a.playlistDetCursor+delta, len(songs))
	case ScreenNowPlaying:
		a.queueCursor = clampCursor(a.queueCursor+delta, len(a.queueSongs))
	case ScreenOnlineResults:
		a.onlineCursor = clampCursor(a.onlineCursor+delta, len(a.onlineResults))
	case ScreenRecommended:
		if a.recActiveGenre != nil {
			a.recResCursor = clampCursor(a.recResCursor+delta, len(a.recResults))
		} else {
			a.recCursor = clampCursor(a.recCursor+delta, len(online.Genres))
		}
	case ScreenAddToPlaylist:
		a.addToPLCursor = clampCursor(a.addToPLCursor+delta, len(a.lib.Playlists))
	case ScreenImportPreview:
		if a.importResult != nil {
			a.importCursor = clampCursor(a.importCursor+delta, len(a.importResult.Tracks))
		}
	}
	return a, nil
}

func clampCursor(idx, length int) int {
	if length <= 0 {
		return 0
	}
	if idx < 0 {
		return 0
	}
	if idx >= length {
		return length - 1
	}
	return idx
}

func (a *App) isTextInputFocused() bool {
	switch a.screen {
	case ScreenLibrary:
		return a.libFiltering
	case ScreenSearch:
		return a.searchActive
	case ScreenAddSong, ScreenCreatePlaylist, ScreenImport, ScreenSpotifyAuth, ScreenYTCookies:
		return true
	case ScreenOnlineSearch:
		return a.onlineInput.Focused()
	case ScreenImportPreview:
		return a.importEditingPLName
	}
	return false
}

func (a *App) handleKey(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()

	// Global quit
	if key == "ctrl+c" {
		a.pl.Stop()
		return a, tea.Quit
	}

	if a.isTooSmall() {
		if key == "q" {
			a.pl.Stop()
			return a, tea.Quit
		}
		return a, nil
	}

	// Modals intercept keys in priority order
	if a.confirmKind != confirmNone {
		return a.updateConfirmModal(key)
	}
	if a.showThemePicker {
		return a.updateThemePicker(key)
	}
	if a.showPalette {
		return a.updateCommandPalette(msg)
	}
	if a.showHelp {
		switch key {
		case "esc", "?", "q", "f1", "enter":
			a.showHelp = false
		}
		return a, nil
	}

	// Global shortcuts when not typing in a text field
	if !a.isTextInputFocused() {
		switch key {
		case "?", "f1":
			a.showHelp = true
			return a, nil
		case "T":
			a.openThemePicker()
			return a, nil
		case ":", "ctrl+p":
			a.openCommandPalette()
			return a, nil
		case "z":
			return a, a.toggleShuffle()
		case "0", "1", "2", "3", "4", "5", "6", "7":
			if !a.isLoading() {
				return a.navigateByKey(key)
			}
		}
	}

	switch a.screen {
	case ScreenHome:
		return a.updateHome(key)
	case ScreenLibrary:
		return a.updateLibrary(msg)
	case ScreenSearch:
		return a.updateSearch(msg)
	case ScreenPlaylists:
		return a.updatePlaylists(key)
	case ScreenPlaylistDetail:
		return a.updatePlaylistDetail(key)
	case ScreenNowPlaying:
		return a.updateNowPlaying(key)
	case ScreenAddSong:
		return a.updateAddSong(msg)
	case ScreenCreatePlaylist:
		return a.updateCreatePlaylist(msg)
	case ScreenAddToPlaylist:
		return a.updateAddToPlaylist(key)
	case ScreenOnlineSearch:
		return a.updateOnlineSearch(msg)
	case ScreenOnlineResults:
		return a.updateOnlineResults(key)
	case ScreenRecommended:
		return a.updateRecommended(key)
	case ScreenImport:
		return a.updateImport(msg)
	case ScreenImportPreview:
		return a.updateImportPreview(msg)
	case ScreenSpotifyAuth:
		return a.updateSpotifyAuth(msg)
	case ScreenYTCookies:
		return a.updateYTCookies(msg)
	}
	return a, nil
}

func (a *App) navigateByKey(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "0":
		a.screen = ScreenHome
	case "1":
		a.screen = ScreenLibrary
		a.libFiltering = false
		a.libFilterInput.Blur()
	case "2":
		a.screen = ScreenSearch
		a.searchActive = true
		a.searchInput.Focus()
		a.searchCursor = 0
		if q := strings.TrimSpace(a.searchInput.Value()); q != "" {
			a.searchResults = a.lib.Search(q)
		} else {
			a.searchResults = nil
		}
	case "3":
		a.screen = ScreenPlaylists
		a.playlistCursor = clampCursor(a.playlistCursor, len(a.lib.Playlists))
	case "4":
		a.screen = ScreenAddSong
		a.resetAddSongForm()
	case "5":
		if !a.onlineLoading {
			if err := online.CheckDeps(); err != nil {
				return a, a.setStatus("Online features unavailable: "+err.Error(), true)
			}
			a.screen = ScreenOnlineSearch
			a.onlineResults = nil
			a.onlineErr = ""
			a.onlineInput.SetValue("")
			a.onlineInput.Focus()
			a.onlineCursor = 0
		}
	case "6":
		if err := online.CheckDeps(); err != nil {
			return a, a.setStatus("Online features unavailable: "+err.Error(), true)
		}
		a.screen = ScreenRecommended
		a.recCursor = 0
		a.recActiveGenre = nil
		a.recResults = nil
		a.recErr = ""
		a.recLoading = false
	case "7":
		a.openImportScreen(a.screen)
	case "n":
		if a.nowPlayingSong != nil {
			a.prevScreen = a.screen
			a.screen = ScreenNowPlaying
		}
	}
	return a, nil
}

// ── Theme Picker & Command Palette ────────────────────────────────────────────

func (a *App) updateThemePicker(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "esc", "q":
		a.themePreset = a.themeBefore
		a.rebuildTheme()
		a.showThemePicker = false
	case "up", "k":
		a.themeCursor = (a.themeCursor - 1 + len(allThemes)) % len(allThemes)
		a.themePreset = ThemePreset(a.themeCursor)
		a.rebuildTheme()
	case "down", "j", "T":
		a.themeCursor = (a.themeCursor + 1) % len(allThemes)
		a.themePreset = ThemePreset(a.themeCursor)
		a.rebuildTheme()
	case "enter":
		a.themePreset = ThemePreset(a.themeCursor)
		a.rebuildTheme()
		SaveThemePreset(a.themePreset)
		a.showThemePicker = false
		return a, a.setStatus("Saved theme: "+a.theme.Name, false)
	}
	return a, nil
}

func (a *App) updateCommandPalette(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()
	cmds := a.filteredPaletteCommands()

	switch key {
	case "esc":
		a.showPalette = false
		a.paletteInput.Blur()
		return a, nil
	case "up":
		a.paletteCursor = clampCursor(a.paletteCursor-1, len(cmds))
		return a, nil
	case "down":
		a.paletteCursor = clampCursor(a.paletteCursor+1, len(cmds))
		return a, nil
	case "enter":
		a.showPalette = false
		a.paletteInput.Blur()
		if len(cmds) > 0 && a.paletteCursor < len(cmds) {
			return a.executePaletteCommand(cmds[a.paletteCursor].id)
		}
		return a, nil
	}

	var cmd tea.Cmd
	a.paletteInput, cmd = a.paletteInput.Update(msg)
	a.paletteCursor = 0
	return a, cmd
}

func (a *App) executePaletteCommand(id string) (tea.Model, tea.Cmd) {
	switch id {
	case "nav:home":
		return a.navigateByKey("0")
	case "nav:library":
		return a.navigateByKey("1")
	case "nav:search":
		return a.navigateByKey("2")
	case "nav:playlists":
		return a.navigateByKey("3")
	case "nav:add":
		return a.navigateByKey("4")
	case "nav:online":
		return a.navigateByKey("5")
	case "nav:genres":
		return a.navigateByKey("6")
	case "nav:import":
		return a.navigateByKey("7")
	case "nav:player":
		if a.nowPlayingSong == nil {
			return a, a.setStatus("No track loaded yet", true)
		}
		return a.navigateByKey("n")
	case "play:pause":
		a.pl.Pause()
		if a.pl.IsPaused() {
			return a, a.setStatus("Paused", false)
		}
		return a, tea.Batch(a.setStatus("Resumed", false), a.syncLoops())
	case "play:next":
		return a, a.advanceQueue()
	case "play:prev":
		return a, a.rewindQueue()
	case "play:stop":
		return a, a.stopPlayback()
	case "play:shuffle":
		return a, a.toggleShuffle()
	case "play:loop":
		return a, a.cycleLoopMode()
	case "ui:viz":
		a.vizMode = VizMode((int(a.vizMode) + 1) % 3)
		return a, a.setStatus("Visualizer: "+a.vizMode.Label(), false)
	case "ui:deck":
		a.deckMode = DeckMode((int(a.deckMode) + 1) % 3)
		return a, a.setStatus("Deck: "+a.deckMode.Label(), false)
	case "ui:theme":
		a.openThemePicker()
	case "ui:help":
		a.showHelp = true
	}
	return a, nil
}

// ── Confirm Modal ─────────────────────────────────────────────────────────────

func (a *App) updateConfirmModal(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "esc", "n", "N":
		a.confirmKind = confirmNone
		return a, nil
	case "y", "Y":
		return a.executeConfirmModal()
	case "left", "right", "tab", "h", "l":
		a.confirmYes = !a.confirmYes
		return a, nil
	case "enter":
		if a.confirmYes {
			return a.executeConfirmModal()
		}
		a.confirmKind = confirmNone
		return a, nil
	}
	return a, nil
}

func (a *App) executeConfirmModal() (tea.Model, tea.Cmd) {
	kind := a.confirmKind
	targetID := a.confirmTargetID
	targetName := a.confirmTargetName
	a.confirmKind = confirmNone
	a.confirmTargetID = ""
	a.confirmTargetName = ""
	a.confirmYes = false

	switch kind {
	case confirmRemoveSong:
		if _, err := a.lib.RemoveSong(targetID); err != nil {
			return a, a.setStatus("Remove error: "+err.Error(), true)
		}
		songs := a.libraryViewSongs()
		a.libCursor = clampCursor(a.libCursor, len(songs))
		return a, a.setStatus("Removed: "+targetName, false)

	case confirmDeletePlaylist:
		if _, err := a.lib.DeletePlaylist(targetID); err != nil {
			return a, a.setStatus("Delete error: "+err.Error(), true)
		}
		a.playlistCursor = clampCursor(a.playlistCursor, len(a.lib.Playlists))
		return a, a.setStatus("Deleted playlist: "+targetName, false)

	case confirmRemoveFromPlaylist:
		if _, err := a.lib.RemoveFromPlaylist(a.activePlaylistID, targetID); err != nil {
			return a, a.setStatus("Remove error: "+err.Error(), true)
		}
		remaining := a.lib.GetPlaylistSongs(a.activePlaylistID)
		a.playlistDetCursor = clampCursor(a.playlistDetCursor, len(remaining))
		return a, a.setStatus("Removed from playlist: "+targetName, false)
	}
	return a, nil
}

// ── Home ────────────────────────────────────────────────────────────────────

func (a *App) updateHome(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "up", "k":
		a.homeCursor = clampCursor(a.homeCursor-1, len(homeMenuItems))
	case "down", "j":
		a.homeCursor = clampCursor(a.homeCursor+1, len(homeMenuItems))
	case "home", "g":
		a.homeCursor = 0
	case "end", "G":
		a.homeCursor = len(homeMenuItems) - 1
	case "enter":
		if a.homeCursor >= 0 && a.homeCursor < len(homeMenuItems) {
			return a.navigateByKey(homeMenuItems[a.homeCursor].key)
		}
	case "n":
		if a.nowPlayingSong != nil {
			a.prevScreen = ScreenHome
			a.screen = ScreenNowPlaying
		}
	case " ", "p":
		if a.nowPlayingSong != nil {
			a.pl.Pause()
			if a.pl.IsPaused() {
				return a, a.setStatus("Paused", false)
			}
			return a, tea.Batch(a.setStatus("Resumed", false), a.syncLoops())
		}
	case "q":
		a.pl.Stop()
		return a, tea.Quit
	}
	return a, nil
}

// ── Library ──────────────────────────────────────────────────────────────────

func (a *App) updateLibrary(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()

	if a.libFiltering {
		switch key {
		case "esc":
			a.libFiltering = false
			a.libFilterInput.SetValue("")
			a.libFilterInput.Blur()
			a.libCursor = 0
			return a, nil
		case "enter", "down":
			a.libFiltering = false
			a.libFilterInput.Blur()
			a.libCursor = clampCursor(a.libCursor, len(a.libraryViewSongs()))
			return a, nil
		default:
			var cmd tea.Cmd
			a.libFilterInput, cmd = a.libFilterInput.Update(msg)
			a.libCursor = 0
			return a, cmd
		}
	}

	songs := a.libraryViewSongs()
	a.libCursor = clampCursor(a.libCursor, len(songs))

	switch key {
	case "/":
		a.libFiltering = true
		a.libFilterInput.Focus()
	case "o":
		a.libSort = SortMode((int(a.libSort) + 1) % 4)
		a.libCursor = 0
		return a, a.setStatus("Sorted by "+a.libSort.Label(), false)
	case "up", "k":
		a.libCursor = clampCursor(a.libCursor-1, len(songs))
	case "down", "j":
		a.libCursor = clampCursor(a.libCursor+1, len(songs))
	case "pgup", "ctrl+u":
		a.libCursor = clampCursor(a.libCursor-8, len(songs))
	case "pgdown", "ctrl+d":
		a.libCursor = clampCursor(a.libCursor+8, len(songs))
	case "home", "g":
		a.libCursor = 0
	case "end", "G":
		a.libCursor = clampCursor(len(songs)-1, len(songs))
	case "enter":
		if len(songs) > 0 {
			a.prevScreen = ScreenLibrary
			a.screen = ScreenNowPlaying
			return a, a.playFromList(songs, a.libCursor)
		}
	case ">", "tab":
		if len(a.queueSongs) > 0 {
			return a, a.advanceQueue()
		}
	case "<", "shift+tab":
		if len(a.queueSongs) > 0 {
			return a, a.rewindQueue()
		}
	case "K", "ctrl+up":
		if a.libSort != SortCustom || strings.TrimSpace(a.libFilterInput.Value()) != "" {
			return a, a.setStatus("Switch to Order sort (o) and clear filter to reorder", true)
		}
		if a.libCursor > 0 && len(songs) > 1 {
			if a.lib.MoveSong(a.libCursor, a.libCursor-1) {
				a.libCursor--
				return a, a.setStatus("Moved up", false)
			}
		}
	case "J", "ctrl+down":
		if a.libSort != SortCustom || strings.TrimSpace(a.libFilterInput.Value()) != "" {
			return a, a.setStatus("Switch to Order sort (o) and clear filter to reorder", true)
		}
		if a.libCursor < len(songs)-1 && len(songs) > 1 {
			if a.lib.MoveSong(a.libCursor, a.libCursor+1) {
				a.libCursor++
				return a, a.setStatus("Moved down", false)
			}
		}
	case "p", " ":
		a.pl.Pause()
		if a.pl.IsPaused() {
			return a, a.setStatus("Paused", false)
		}
		return a, tea.Batch(a.setStatus("Resumed", false), a.syncLoops())
	case "s":
		return a, a.stopPlayback()
	case "plus", "=", "+":
		a.pl.VolumeUp()
		pct := int(math.Round(a.pl.GetVolume() * 100))
		return a, a.setStatus(fmt.Sprintf("Volume: %d%%", pct), false)
	case "minus", "-":
		a.pl.VolumeDown()
		pct := int(math.Round(a.pl.GetVolume() * 100))
		return a, a.setStatus(fmt.Sprintf("Volume: %d%%", pct), false)
	case "repeat", "R", "r":
		return a, a.cycleLoopMode()
	case "d":
		if len(songs) > 0 {
			target := songs[a.libCursor]
			a.confirmKind = confirmRemoveSong
			a.confirmTitle = "Remove Song"
			a.confirmMessage = fmt.Sprintf("Remove %q from your library? It will also be removed from playlists.", target.Title)
			a.confirmTargetID = target.ID
			a.confirmTargetName = target.Title
			a.confirmYes = false
		}
	case "a":
		if len(songs) > 0 {
			a.addToPLSongID = songs[a.libCursor].ID
			a.prevScreen = ScreenLibrary
			a.addToPLCursor = 0
			a.screen = ScreenAddToPlaylist
		}
	case "n":
		if a.nowPlayingSong != nil {
			a.prevScreen = ScreenLibrary
			a.screen = ScreenNowPlaying
		}
	case "esc":
		if strings.TrimSpace(a.libFilterInput.Value()) != "" {
			a.libFilterInput.SetValue("")
			a.libCursor = 0
			return a, nil
		}
		a.screen = ScreenHome
	case "h":
		a.screen = ScreenHome
	}
	return a, nil
}

// ── Search ───────────────────────────────────────────────────────────────────

func (a *App) updateSearch(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()

	if a.searchActive {
		switch key {
		case "esc":
			a.searchActive = false
			a.searchInput.Blur()
		case "enter", "down":
			q := strings.TrimSpace(a.searchInput.Value())
			if q != "" {
				a.searchResults = a.lib.Search(q)
				a.searchCursor = 0
			}
			a.searchActive = false
			a.searchInput.Blur()
		default:
			var cmd tea.Cmd
			a.searchInput, cmd = a.searchInput.Update(msg)
			q := strings.TrimSpace(a.searchInput.Value())
			if q == "" {
				a.searchResults = nil
			} else {
				a.searchResults = a.lib.Search(q)
			}
			a.searchCursor = 0
			return a, cmd
		}
		return a, nil
	}

	switch key {
	case "/":
		a.searchActive = true
		a.searchInput.Focus()
	case "up", "k":
		a.searchCursor = clampCursor(a.searchCursor-1, len(a.searchResults))
	case "down", "j":
		a.searchCursor = clampCursor(a.searchCursor+1, len(a.searchResults))
	case "home", "g":
		a.searchCursor = 0
	case "end", "G":
		a.searchCursor = clampCursor(len(a.searchResults)-1, len(a.searchResults))
	case "enter":
		if len(a.searchResults) > 0 && a.searchCursor < len(a.searchResults) {
			a.prevScreen = ScreenSearch
			a.screen = ScreenNowPlaying
			return a, a.playFromList(a.searchResults, a.searchCursor)
		}
	case "a":
		if len(a.searchResults) > 0 && a.searchCursor < len(a.searchResults) {
			a.addToPLSongID = a.searchResults[a.searchCursor].ID
			a.prevScreen = ScreenSearch
			a.addToPLCursor = 0
			a.screen = ScreenAddToPlaylist
		}
	case "n":
		if a.nowPlayingSong != nil {
			a.prevScreen = ScreenSearch
			a.screen = ScreenNowPlaying
		}
	case "esc", "h":
		a.screen = ScreenHome
	}
	return a, nil
}

// ── Playlists ────────────────────────────────────────────────────────────────

func (a *App) updatePlaylists(key string) (tea.Model, tea.Cmd) {
	pls := a.lib.Playlists
	a.playlistCursor = clampCursor(a.playlistCursor, len(pls))

	switch key {
	case "up", "k":
		a.playlistCursor = clampCursor(a.playlistCursor-1, len(pls))
	case "down", "j":
		a.playlistCursor = clampCursor(a.playlistCursor+1, len(pls))
	case "home", "g":
		a.playlistCursor = 0
	case "end", "G":
		a.playlistCursor = clampCursor(len(pls)-1, len(pls))
	case "enter":
		if len(pls) > 0 && a.playlistCursor < len(pls) {
			a.activePlaylistID = pls[a.playlistCursor].ID
			a.playlistDetCursor = 0
			a.screen = ScreenPlaylistDetail
		}
	case "c":
		a.screen = ScreenCreatePlaylist
		a.createPLInput.SetValue("")
		a.createPLInput.Focus()
	case "i":
		a.openImportScreen(ScreenPlaylists)
	case "d":
		if len(pls) > 0 && a.playlistCursor < len(pls) {
			target := pls[a.playlistCursor]
			a.confirmKind = confirmDeletePlaylist
			a.confirmTitle = "Delete Playlist"
			a.confirmMessage = fmt.Sprintf("Delete playlist %q (%d songs)? Songs stay in your library.", target.Name, len(target.SongIDs))
			a.confirmTargetID = target.ID
			a.confirmTargetName = target.Name
			a.confirmYes = false
		}
	case "n":
		if a.nowPlayingSong != nil {
			a.prevScreen = ScreenPlaylists
			a.screen = ScreenNowPlaying
		}
	case "esc", "h":
		a.screen = ScreenHome
	}
	return a, nil
}

// ── Playlist Detail ───────────────────────────────────────────────────────────

func (a *App) updatePlaylistDetail(key string) (tea.Model, tea.Cmd) {
	pl, ok := a.lib.FindPlaylistByID(a.activePlaylistID)
	if !ok {
		a.activePlaylistID = ""
		a.screen = ScreenPlaylists
		return a, nil
	}
	songs := a.lib.GetPlaylistSongs(pl.ID)
	a.playlistDetCursor = clampCursor(a.playlistDetCursor, len(songs))

	switch key {
	case "up", "k":
		a.playlistDetCursor = clampCursor(a.playlistDetCursor-1, len(songs))
	case "down", "j":
		a.playlistDetCursor = clampCursor(a.playlistDetCursor+1, len(songs))
	case "pgup", "ctrl+u":
		a.playlistDetCursor = clampCursor(a.playlistDetCursor-8, len(songs))
	case "pgdown", "ctrl+d":
		a.playlistDetCursor = clampCursor(a.playlistDetCursor+8, len(songs))
	case "home", "g":
		a.playlistDetCursor = 0
	case "end", "G":
		a.playlistDetCursor = clampCursor(len(songs)-1, len(songs))
	case "enter":
		if len(songs) > 0 {
			a.prevScreen = ScreenPlaylistDetail
			a.screen = ScreenNowPlaying
			return a, a.playFromList(songs, a.playlistDetCursor)
		}
	case ">", "tab":
		if len(a.queueSongs) > 0 {
			return a, a.advanceQueue()
		}
	case "<", "shift+tab":
		if len(a.queueSongs) > 0 {
			return a, a.rewindQueue()
		}
	case "K", "ctrl+up":
		if a.playlistDetCursor > 0 && len(songs) > 1 {
			if a.lib.MovePlaylistSong(pl.ID, a.playlistDetCursor, a.playlistDetCursor-1) {
				a.playlistDetCursor--
				return a, a.setStatus("Moved up", false)
			}
		}
	case "J", "ctrl+down":
		if a.playlistDetCursor < len(songs)-1 && len(songs) > 1 {
			if a.lib.MovePlaylistSong(pl.ID, a.playlistDetCursor, a.playlistDetCursor+1) {
				a.playlistDetCursor++
				return a, a.setStatus("Moved down", false)
			}
		}
	case "p", " ":
		a.pl.Pause()
		if a.pl.IsPaused() {
			return a, a.setStatus("Paused", false)
		}
		return a, tea.Batch(a.setStatus("Resumed", false), a.syncLoops())
	case "s":
		return a, a.stopPlayback()
	case "plus", "=", "+":
		a.pl.VolumeUp()
		pct := int(math.Round(a.pl.GetVolume() * 100))
		return a, a.setStatus(fmt.Sprintf("Volume: %d%%", pct), false)
	case "minus", "-":
		a.pl.VolumeDown()
		pct := int(math.Round(a.pl.GetVolume() * 100))
		return a, a.setStatus(fmt.Sprintf("Volume: %d%%", pct), false)
	case "repeat", "R", "r":
		return a, a.cycleLoopMode()
	case "d":
		if len(songs) > 0 {
			target := songs[a.playlistDetCursor]
			a.confirmKind = confirmRemoveFromPlaylist
			a.confirmTitle = "Remove from Playlist"
			a.confirmMessage = fmt.Sprintf("Remove %q from %q?", target.Title, pl.Name)
			a.confirmTargetID = target.ID
			a.confirmTargetName = target.Title
			a.confirmYes = false
		}
	case "n":
		if a.nowPlayingSong != nil {
			a.prevScreen = ScreenPlaylistDetail
			a.screen = ScreenNowPlaying
		}
	case "esc", "h":
		a.screen = ScreenPlaylists
	}
	return a, nil
}

// ── Now Playing ───────────────────────────────────────────────────────────────

func (a *App) cycleLoopMode() tea.Cmd {
	switch a.loopMode {
	case LoopOff:
		a.loopMode = LoopAll
		return a.setStatus("Loop: All Tracks", false)
	case LoopAll:
		a.loopMode = LoopOne
		return a.setStatus("Loop: Current Track", false)
	case LoopOne:
		a.loopMode = LoopOff
		return a.setStatus("Loop: Off", false)
	}
	return nil
}

func (a *App) toggleShuffle() tea.Cmd {
	a.shuffleMode = !a.shuffleMode
	if len(a.queueSongs) <= 1 {
		if a.shuffleMode {
			return a.setStatus("Shuffle: On", false)
		}
		return a.setStatus("Shuffle: Off", false)
	}

	current := a.queueSongs[a.queueIndex]
	if a.shuffleMode {
		if len(a.origQueueSongs) == 0 {
			a.origQueueSongs = make([]library.Song, len(a.queueSongs))
			copy(a.origQueueSongs, a.queueSongs)
		}
		// Keep currently playing song at index 0 and shuffle remaining tracks
		rest := make([]library.Song, 0, len(a.queueSongs)-1)
		for i, s := range a.queueSongs {
			if i != a.queueIndex {
				rest = append(rest, s)
			}
		}
		r := rand.New(rand.NewSource(time.Now().UnixNano()))
		r.Shuffle(len(rest), func(i, j int) {
			rest[i], rest[j] = rest[j], rest[i]
		})
		a.queueSongs = append([]library.Song{current}, rest...)
		a.queueIndex = 0
		a.queueCursor = 0
		return a.setStatus("Shuffle: On", false)
	}

	if len(a.origQueueSongs) > 0 {
		a.queueSongs = make([]library.Song, len(a.origQueueSongs))
		copy(a.queueSongs, a.origQueueSongs)
		for i, s := range a.queueSongs {
			if s.ID == current.ID && s.Title == current.Title {
				a.queueIndex = i
				break
			}
		}
		a.queueCursor = a.queueIndex
	}
	return a.setStatus("Shuffle: Off", false)
}

func (a *App) updateNowPlaying(key string) (tea.Model, tea.Cmd) {
	switch key {
	case "up", "k":
		a.queueCursor = clampCursor(a.queueCursor-1, len(a.queueSongs))
	case "down", "j":
		a.queueCursor = clampCursor(a.queueCursor+1, len(a.queueSongs))
	case "enter":
		if len(a.queueSongs) > 0 && a.queueCursor >= 0 && a.queueCursor < len(a.queueSongs) {
			a.queueIndex = a.queueCursor
			return a, a.playCurrent()
		}
	case "v":
		a.vizMode = VizMode((int(a.vizMode) + 1) % 3)
		return a, a.setStatus("Visualizer: "+a.vizMode.Label(), false)
	case "c":
		a.deckMode = DeckMode((int(a.deckMode) + 1) % 3)
		return a, a.setStatus("Deck: "+a.deckMode.Label(), false)
	case "p", " ":
		a.pl.Pause()
		if a.pl.IsPaused() {
			return a, a.setStatus("Paused", false)
		}
		return a, tea.Batch(a.setStatus("Resumed", false), a.syncLoops())
	case "s":
		return a, a.stopPlayback()
	case ">", "tab":
		return a, a.advanceQueue()
	case "<", "shift+tab":
		return a, a.rewindQueue()
	case "plus", "=", "+":
		a.pl.VolumeUp()
		pct := int(math.Round(a.pl.GetVolume() * 100))
		return a, a.setStatus(fmt.Sprintf("Volume: %d%%", pct), false)
	case "minus", "-":
		a.pl.VolumeDown()
		pct := int(math.Round(a.pl.GetVolume() * 100))
		return a, a.setStatus(fmt.Sprintf("Volume: %d%%", pct), false)
	case "left", ",":
		a.pl.Seek(-5 * time.Second)
		return a, a.setStatus("Seek -5s", false)
	case "right", ".":
		a.pl.Seek(5 * time.Second)
		return a, a.setStatus("Seek +5s", false)
	case "[":
		a.pl.Seek(-15 * time.Second)
		return a, a.setStatus("Seek -15s", false)
	case "]":
		a.pl.Seek(15 * time.Second)
		return a, a.setStatus("Seek +15s", false)
	case "repeat", "R", "r":
		if a.nowPlayingSong == nil && a.playErr != "" && len(a.queueSongs) > 0 {
			return a, a.playCurrent()
		}
		return a, a.cycleLoopMode()
	case "esc", "h":
		if a.onlineLoading && a.nowPlayingSong == nil {
			a.playGen++
			a.onlineLoading = false
		}
		a.playErr = ""
		back := a.prevScreen
		if back == ScreenNowPlaying || back == ScreenNone {
			back = ScreenHome
		}
		a.screen = back
	case "l", "m":
		a.screen = ScreenLibrary
	}
	return a, nil
}

// ── Add Song Form ─────────────────────────────────────────────────────────────

func (a *App) updateAddSong(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()
	switch key {
	case "esc":
		a.screen = ScreenHome
		return a, nil
	case "tab", "down":
		a.addSongFields[a.addSongFocus].Blur()
		a.addSongFocus = (a.addSongFocus + 1) % len(a.addSongFields)
		a.addSongFields[a.addSongFocus].Focus()
		return a, nil
	case "shift+tab", "up":
		a.addSongFields[a.addSongFocus].Blur()
		a.addSongFocus = (a.addSongFocus - 1 + len(a.addSongFields)) % len(a.addSongFields)
		a.addSongFields[a.addSongFocus].Focus()
		return a, nil
	case "enter":
		if a.addSongFocus < len(a.addSongFields)-1 {
			a.addSongFields[a.addSongFocus].Blur()
			a.addSongFocus++
			a.addSongFields[a.addSongFocus].Focus()
			var cmd tea.Cmd
			a.addSongFields[a.addSongFocus], cmd = a.addSongFields[a.addSongFocus].Update(msg)
			return a, cmd
		}
		title := strings.TrimSpace(a.addSongFields[0].Value())
		artist := strings.TrimSpace(a.addSongFields[1].Value())
		album := strings.TrimSpace(a.addSongFields[2].Value())
		genre := strings.TrimSpace(a.addSongFields[3].Value())
		fp := strings.TrimSpace(a.addSongFields[4].Value())
		durStr := strings.TrimSpace(a.addSongFields[5].Value())
		if title == "" || fp == "" {
			return a, a.setStatus("Title and File Path are required", true)
		}
		dur := 0
		if durStr != "" {
			var err error
			dur, err = strconv.Atoi(durStr)
			if err != nil {
				return a, a.setStatus("Duration must be a number in seconds", true)
			}
		} else {
			detected, err := library.DetectDuration(fp)
			if err != nil || detected <= 0 {
				return a, a.setStatus("Could not auto-detect duration: please specify duration in seconds", true)
			}
			dur = detected
		}
		if _, err := a.lib.AddSong(title, artist, album, genre, fp, dur); err != nil {
			return a, a.setStatus("Save error: "+err.Error(), true)
		}
		cmd := a.setStatus("Song added: "+title, false)
		a.screen = ScreenLibrary
		a.libCursor = len(a.lib.Songs) - 1
		return a, cmd
	}
	var cmd tea.Cmd
	a.addSongFields[a.addSongFocus], cmd = a.addSongFields[a.addSongFocus].Update(msg)
	return a, cmd
}

func (a *App) resetAddSongForm() {
	for i := range a.addSongFields {
		a.addSongFields[i].SetValue("")
		a.addSongFields[i].Blur()
	}
	a.addSongFocus = 0
	a.addSongFields[0].Focus()
}

// ── Create Playlist ───────────────────────────────────────────────────────────

func (a *App) updateCreatePlaylist(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()
	switch key {
	case "esc":
		a.screen = ScreenPlaylists
		return a, nil
	case "enter":
		name := strings.TrimSpace(a.createPLInput.Value())
		if name == "" {
			return a, a.setStatus("Playlist name cannot be empty", true)
		}
		if _, err := a.lib.CreatePlaylist(name); err != nil {
			return a, a.setStatus("Save error: "+err.Error(), true)
		}
		cmd := a.setStatus("Playlist created: "+name, false)
		a.screen = ScreenPlaylists
		a.playlistCursor = len(a.lib.Playlists) - 1
		return a, cmd
	}
	var cmd tea.Cmd
	a.createPLInput, cmd = a.createPLInput.Update(msg)
	return a, cmd
}

// ── Add to Playlist selection ─────────────────────────────────────────────────

func (a *App) updateAddToPlaylist(key string) (tea.Model, tea.Cmd) {
	pls := a.lib.Playlists
	switch key {
	case "up", "k":
		a.addToPLCursor = clampCursor(a.addToPLCursor-1, len(pls))
	case "down", "j":
		a.addToPLCursor = clampCursor(a.addToPLCursor+1, len(pls))
	case "enter":
		if len(pls) > 0 && a.addToPLCursor < len(pls) {
			ok, err := a.lib.AddToPlaylist(pls[a.addToPLCursor].ID, a.addToPLSongID)
			a.addToPLSongID = ""
			if err != nil {
				return a, a.setStatus("Save error: "+err.Error(), true)
			}
			a.screen = a.prevScreen
			if ok {
				return a, a.setStatus("Added to "+pls[a.addToPLCursor].Name, false)
			}
			return a, a.setStatus("Song already in playlist", true)
		}
	case "esc", "h":
		a.addToPLSongID = ""
		a.screen = a.prevScreen
	}
	return a, nil
}

// ── Queue helpers ─────────────────────────────────────────────────────────────

func (a *App) playFromList(songs []library.Song, idx int) tea.Cmd {
	if idx < 0 || idx >= len(songs) {
		return nil
	}
	a.origQueueSongs = make([]library.Song, len(songs))
	copy(a.origQueueSongs, songs)

	if a.shuffleMode && len(songs) > 1 {
		picked := songs[idx]
		rest := make([]library.Song, 0, len(songs)-1)
		for i, s := range songs {
			if i != idx {
				rest = append(rest, s)
			}
		}
		r := rand.New(rand.NewSource(time.Now().UnixNano()))
		r.Shuffle(len(rest), func(i, j int) {
			rest[i], rest[j] = rest[j], rest[i]
		})
		a.queueSongs = append([]library.Song{picked}, rest...)
		a.queueIndex = 0
		a.queueCursor = 0
	} else {
		a.queueSongs = make([]library.Song, len(songs))
		copy(a.queueSongs, songs)
		a.queueIndex = idx
		a.queueCursor = idx
	}
	return a.playCurrent()
}

func (a *App) stopPlayback() tea.Cmd {
	a.playGen++
	a.onlineLoading = false
	a.recLoading = false
	a.playErr = ""
	a.pl.Stop()
	a.nowPlayingSong = nil
	a.queueSongs = nil
	a.origQueueSongs = nil
	a.queueIndex = 0
	a.queueCursor = 0
	return a.setStatus("Stopped", false)
}

func (a *App) prefetchNextTrack() {
	nextIdx := a.queueIndex + 1
	if nextIdx >= len(a.queueSongs) {
		if a.loopMode == LoopAll && len(a.queueSongs) > 1 {
			nextIdx = 0
		} else {
			return
		}
	}
	next := a.queueSongs[nextIdx]
	if isURL(next.FilePath) {
		go online.PrefetchTrack(next.FilePath)
	}
}

func (a *App) playCurrent() tea.Cmd {
	if a.queueIndex < 0 || a.queueIndex >= len(a.queueSongs) {
		return nil
	}
	a.playErr = ""
	a.queueCursor = a.queueIndex
	a.playGen++
	gen := a.playGen
	song := a.queueSongs[a.queueIndex]

	if isURL(song.FilePath) {
		a.onlineLoading = true
		s := song
		return tea.Batch(
			a.beginLoading(),
			func() tea.Msg {
				return reDownloadSavedTrack(gen, s)
			},
		)
	}

	if err := validateAudioPath(song.FilePath); err != nil {
		a.playErr = err.Error()
		cmd := a.setStatus("Cannot play '"+song.Title+"': "+err.Error(), true)
		a.nowPlayingSong = nil
		return cmd
	}
	if err := a.pl.Play(song.FilePath); err != nil {
		a.playErr = err.Error()
		cmd := a.setStatus("Playback error: "+err.Error(), true)
		a.nowPlayingSong = nil
		return cmd
	}
	cp := song
	a.nowPlayingSong = &cp
	a.prefetchNextTrack()
	return a.syncLoops()
}

func isURL(path string) bool {
	lower := strings.ToLower(strings.TrimSpace(path))
	return strings.HasPrefix(lower, "http://") ||
		strings.HasPrefix(lower, "https://") ||
		strings.HasPrefix(lower, "ytsearch1:") ||
		strings.HasPrefix(lower, "ytsearch:")
}

func reDownloadSavedTrack(gen uint64, song library.Song) savedTrackReadyMsg {
	if err := online.CheckDeps(); err != nil {
		return savedTrackReadyMsg{gen: gen, err: err}
	}
	path, err := online.YtdlpDownloadTemp(song.FilePath)
	if err != nil {
		return savedTrackReadyMsg{gen: gen, err: err}
	}
	return savedTrackReadyMsg{gen: gen, tempPath: path, song: song}
}

func validateAudioPath(path string) error {
	lower := strings.ToLower(path)
	if strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://") ||
		strings.HasPrefix(lower, "\\\\") || strings.HasPrefix(lower, "//") ||
		strings.Contains(lower, "://") {
		return fmt.Errorf("URL path — use Online Browse to play streams")
	}
	validExt := map[string]bool{".mp3": true, ".wav": true, ".flac": true}
	ext := filepath.Ext(lower)
	if !validExt[ext] {
		return fmt.Errorf("unsupported format '%s' (need .mp3, .wav, or .flac)", ext)
	}
	if _, err := os.Stat(path); err != nil {
		if os.IsNotExist(err) {
			return fmt.Errorf("file not found — was it moved or deleted?")
		}
		return fmt.Errorf("cannot access file: %w", err)
	}
	return nil
}

func (a *App) advanceQueue() tea.Cmd {
	if len(a.queueSongs) == 0 {
		a.pl.Stop()
		a.nowPlayingSong = nil
		return nil
	}
	if a.loopMode == LoopOne {
		return a.playCurrent()
	}
	if a.queueIndex < len(a.queueSongs)-1 {
		a.queueIndex++
		return a.playCurrent()
	}
	if a.loopMode == LoopAll {
		a.queueIndex = 0
		return a.playCurrent()
	}
	a.pl.Stop()
	a.nowPlayingSong = nil
	return nil
}

func (a *App) rewindQueue() tea.Cmd {
	if len(a.queueSongs) == 0 {
		return nil
	}
	if a.loopMode == LoopOne {
		return a.playCurrent()
	}
	if a.queueIndex > 0 {
		a.queueIndex--
		return a.playCurrent()
	}
	if a.loopMode == LoopAll {
		a.queueIndex = len(a.queueSongs) - 1
		return a.playCurrent()
	}
	return nil
}

// ── Online Search ─────────────────────────────────────────────────────────────

func (a *App) updateOnlineSearch(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()

	if !a.onlineInput.Focused() {
		switch key {
		case "enter", "/":
			a.onlineInput.Focus()
			return a, nil
		case "esc", "h":
			a.screen = ScreenHome
			return a, nil
		}
		return a, nil
	}

	switch key {
	case "esc":
		a.onlineInput.Blur()
		return a, nil
	case "enter":
		q := strings.TrimSpace(a.onlineInput.Value())
		if q == "" {
			return a, nil
		}
		if online.LooksLikeImportURL(q) {
			a.openImportScreen(ScreenOnlineSearch)
			a.importInput.SetValue(q)
			return a, a.startImportFetch(q)
		}
		a.onlineGen++
		gen := a.onlineGen
		a.onlineLoading = true
		a.onlineErr = ""
		a.onlineResults = nil
		a.screen = ScreenOnlineResults
		return a, tea.Batch(
			a.beginLoading(),
			func() tea.Msg {
				return doOnlineSearch(gen, q)
			},
		)
	default:
		var cmd tea.Cmd
		a.onlineInput, cmd = a.onlineInput.Update(msg)
		return a, cmd
	}
}

func doOnlineSearch(gen uint64, query string) tea.Msg {
	tracks, err := online.YtdlpSearch(query, 10)
	if err != nil {
		return onlineResultsMsg{gen: gen, err: err}
	}
	return onlineResultsMsg{gen: gen, tracks: tracks}
}

// ── Online Results ────────────────────────────────────────────────────────────

func (a *App) updateOnlineResults(key string) (tea.Model, tea.Cmd) {
	if a.onlineLoading {
		if key == "esc" || key == "h" {
			a.onlineGen++
			a.playGen++
			a.onlineLoading = false
			a.screen = ScreenOnlineSearch
			a.onlineInput.Focus()
		}
		return a, nil
	}

	switch key {
	case "up", "k":
		a.onlineCursor = clampCursor(a.onlineCursor-1, len(a.onlineResults))
	case "down", "j":
		a.onlineCursor = clampCursor(a.onlineCursor+1, len(a.onlineResults))
	case "home", "g":
		a.onlineCursor = 0
	case "end", "G":
		a.onlineCursor = clampCursor(len(a.onlineResults)-1, len(a.onlineResults))
	case "enter":
		if len(a.onlineResults) == 0 || a.onlineCursor >= len(a.onlineResults) {
			return a, nil
		}
		track := a.onlineResults[a.onlineCursor]
		a.playGen++
		gen := a.playGen
		a.onlineLoading = true
		a.prevScreen = ScreenOnlineResults
		return a, tea.Batch(
			a.beginLoading(),
			func() tea.Msg {
				return playOnlineTrack(gen, track)
			},
		)
	case "s", "a":
		if len(a.onlineResults) > 0 && a.onlineCursor < len(a.onlineResults) {
			t := a.onlineResults[a.onlineCursor]
			if a.lib.SongExists(t.StreamURL, t.Title, t.Artist) {
				return a, a.setStatus("Already saved in library: "+t.Title, true)
			}
			if _, err := a.lib.AddSong(t.Title, t.Artist, t.Album, "Online / "+t.Source, t.StreamURL, t.Duration); err != nil {
				return a, a.setStatus("Save error: "+err.Error(), true)
			}
			return a, a.setStatus("Saved to library: "+t.Title, false)
		}
	case "n":
		if a.nowPlayingSong != nil {
			a.prevScreen = ScreenOnlineResults
			a.screen = ScreenNowPlaying
		}
	case "esc", "h":
		a.onlineCursor = 0
		a.screen = ScreenOnlineSearch
		a.onlineInput.Focus()
	}
	return a, nil
}

func playOnlineTrack(gen uint64, track online.OnlineTrack) tea.Msg {
	path, err := online.YtdlpDownloadTemp(track.StreamURL)
	return onlinePlayReadyMsg{gen: gen, tempPath: path, track: track, err: err}
}

// ── Recommended ───────────────────────────────────────────────────────────────

func (a *App) updateRecommended(key string) (tea.Model, tea.Cmd) {
	genres := online.Genres

	if a.recActiveGenre != nil {
		if a.recLoading {
			if key == "esc" || key == "h" {
				a.recGen++
				a.playGen++
				a.recLoading = false
				a.recActiveGenre = nil
			}
			return a, nil
		}
		switch key {
		case "up", "k":
			a.recResCursor = clampCursor(a.recResCursor-1, len(a.recResults))
		case "down", "j":
			a.recResCursor = clampCursor(a.recResCursor+1, len(a.recResults))
		case "home", "g":
			a.recResCursor = 0
		case "end", "G":
			a.recResCursor = clampCursor(len(a.recResults)-1, len(a.recResults))
		case "enter":
			if len(a.recResults) > 0 && a.recResCursor < len(a.recResults) {
				track := a.recResults[a.recResCursor]
				a.playGen++
				gen := a.playGen
				a.recLoading = true
				a.prevScreen = ScreenRecommended
				return a, tea.Batch(
					a.beginLoading(),
					func() tea.Msg {
						return playOnlineTrack(gen, track)
					},
				)
			}
		case "s", "a":
			if len(a.recResults) > 0 && a.recResCursor < len(a.recResults) {
				t := a.recResults[a.recResCursor]
				if a.lib.SongExists(t.StreamURL, t.Title, t.Artist) {
					return a, a.setStatus("Already saved in library: "+t.Title, true)
				}
				if _, err := a.lib.AddSong(t.Title, t.Artist, t.Album, a.recActiveGenre.Name, t.StreamURL, t.Duration); err != nil {
					return a, a.setStatus("Save error: "+err.Error(), true)
				}
				return a, a.setStatus("Saved to library: "+t.Title, false)
			}
		case "b", "esc":
			a.recActiveGenre = nil
			a.recResults = nil
			a.recErr = ""
		case "n":
			if a.nowPlayingSong != nil {
				a.prevScreen = ScreenRecommended
				a.screen = ScreenNowPlaying
			}
		case "h":
			a.screen = ScreenHome
		}
		return a, nil
	}

	switch key {
	case "up", "k", "left":
		a.recCursor = clampCursor(a.recCursor-1, len(genres))
	case "down", "j", "right":
		a.recCursor = clampCursor(a.recCursor+1, len(genres))
	case "home", "g":
		a.recCursor = 0
	case "end", "G":
		a.recCursor = clampCursor(len(genres)-1, len(genres))
	case "enter":
		if a.recCursor < 0 || a.recCursor >= len(genres) {
			return a, nil
		}
		g := genres[a.recCursor]
		a.recGen++
		gen := a.recGen
		a.recActiveGenre = &online.Genres[a.recCursor]
		a.recLoading = true
		a.recErr = ""
		a.recResults = nil
		a.recResCursor = 0
		return a, tea.Batch(
			a.beginLoading(),
			func() tea.Msg {
				tracks, err := online.RecommendedSearch(g)
				return recResultsMsg{gen: gen, tracks: tracks, err: err}
			},
		)
	case "n":
		if a.nowPlayingSong != nil {
			a.prevScreen = ScreenRecommended
			a.screen = ScreenNowPlaying
		}
	case "esc", "h":
		a.screen = ScreenHome
	}
	return a, nil
}

// ── Import URL / Playlist / Liked Music ──────────────────────────────────────

var cookieBrowserOptions = []string{"", "chrome", "edge", "firefox", "brave", "opera", "vivaldi", "cookies.txt"}

func (a *App) openImportScreen(returnTo Screen) {
	a.importReturnScreen = returnTo
	a.importErr = ""
	a.importLoading = false
	a.importResult = nil
	a.importSelected = nil
	a.importAlreadySaved = nil
	a.importEditingPLName = false
	a.importInput.SetValue("")
	a.importInput.Focus()
	if online.DefaultCookiesFile() != "" && a.importCookieIdx == 0 {
		a.importCookieIdx = len(cookieBrowserOptions) - 1
	}
	a.screen = ScreenImport
}

func (a *App) currentCookieLabel() string {
	opt := cookieBrowserOptions[a.importCookieIdx%len(cookieBrowserOptions)]
	switch opt {
	case "":
		return "None (public URLs)"
	case "cookies.txt":
		if online.DefaultCookiesFile() != "" {
			return "cookies.txt (saved ✓)"
		}
		return "cookies.txt (not set — press Ctrl+K)"
	default:
		return opt + " (browser cookies)"
	}
}

func (a *App) currentImportOptions() (online.ImportOptions, error) {
	opt := cookieBrowserOptions[a.importCookieIdx%len(cookieBrowserOptions)]
	if opt == "cookies.txt" {
		p := online.DefaultCookiesFile()
		if p == "" {
			return online.ImportOptions{}, fmt.Errorf("cookies.txt not configured yet — press [Ctrl+K] to paste 'Copy as cURL' from Chrome/Edge DevTools, or save cookies.txt to %s", online.CookiesFilePath())
		}
		return online.ImportOptions{CookiesFile: p}, nil
	}
	return online.ImportOptions{CookieBrowser: opt}, nil
}

func (a *App) startImportFetch(rawInput string) tea.Cmd {
	opts, err := a.currentImportOptions()
	if err != nil {
		a.importErr = err.Error()
		return nil
	}
	a.importGen++
	gen := a.importGen
	a.importLoading = true
	a.importErr = ""
	a.importInput.Blur()
	return tea.Batch(
		a.beginLoading(),
		func() tea.Msg {
			res, err := online.ImportFromInput(rawInput, opts)
			return importFetchMsg{gen: gen, result: res, err: err}
		},
	)
}

func (a *App) populateImportPreview(res *online.ImportPlaylistResult) {
	a.importResult = res
	n := len(res.Tracks)
	a.importSelected = make([]bool, n)
	a.importAlreadySaved = make([]bool, n)
	for i, t := range res.Tracks {
		a.importSelected[i] = true
		if a.lib.SongExists(t.StreamURL, t.Title, t.Artist) {
			a.importAlreadySaved[i] = true
		}
	}
	a.importCursor = 0
	a.importPLNameInput.SetValue(res.PlaylistName)
	a.importPLNameInput.Blur()
	a.importEditingPLName = false
	a.importSaveToPlaylist = n > 1 || res.Source == online.SourceSpotify || res.Source == online.SourceFile
	a.screen = ScreenImportPreview
}

func (a *App) updateImport(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()

	if a.importLoading {
		if key == "esc" {
			a.importLoading = false
			a.importInput.Focus()
		}
		return a, nil
	}

	switch key {
	case "esc":
		back := a.importReturnScreen
		if back == ScreenNone {
			back = ScreenHome
		}
		a.screen = back
		return a, nil
	case "tab":
		a.importCookieIdx = (a.importCookieIdx + 1) % len(cookieBrowserOptions)
		a.importErr = ""
		return a, nil
	case "ctrl+l":
		a.importInput.SetValue("https://music.youtube.com/playlist?list=LM")
		a.importInput.CursorEnd()
		a.importInput.Focus()
		if online.DefaultCookiesFile() != "" {
			a.importCookieIdx = len(cookieBrowserOptions) - 1
			a.importErr = ""
			return a, a.setStatus("Filled YT Music Liked Music (using saved cookies.txt) — press Enter to fetch", false)
		}
		if a.importCookieIdx == 0 {
			a.importCookieIdx = 1
		}
		a.importErr = ""
		return a, a.setStatus("Filled YT Music Liked Music — press Ctrl+K to paste DevTools cookies or Tab to pick browser", false)
	case "ctrl+k":
		a.ytCookiesErr = ""
		a.ytCookiesInput.SetValue("")
		a.ytCookiesInput.Focus()
		a.screen = ScreenYTCookies
		return a, nil
	case "ctrl+o":
		a.spotifyAuthErr = ""
		a.spotifyAuthLoading = false
		a.spotifyClientIDInput.Focus()
		a.screen = ScreenSpotifyAuth
		return a, nil
	case "enter":
		q := strings.TrimSpace(a.importInput.Value())
		if q == "" {
			a.importErr = "Paste a YouTube, YouTube Music, or Spotify URL (or CSV/JSON file path)"
			return a, nil
		}
		return a, a.startImportFetch(q)
	}

	var cmd tea.Cmd
	a.importInput, cmd = a.importInput.Update(msg)
	return a, cmd
}

func (a *App) updateImportPreview(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()
	if a.importResult == nil {
		a.screen = ScreenImport
		a.importInput.Focus()
		return a, nil
	}

	if a.importEditingPLName {
		switch key {
		case "enter", "esc":
			a.importEditingPLName = false
			a.importPLNameInput.Blur()
			return a, nil
		}
		var cmd tea.Cmd
		a.importPLNameInput, cmd = a.importPLNameInput.Update(msg)
		return a, cmd
	}

	tracks := a.importResult.Tracks
	switch key {
	case "up", "k":
		a.importCursor = clampCursor(a.importCursor-1, len(tracks))
	case "down", "j":
		a.importCursor = clampCursor(a.importCursor+1, len(tracks))
	case "home", "g":
		a.importCursor = 0
	case "end", "G":
		a.importCursor = clampCursor(len(tracks)-1, len(tracks))
	case " ":
		if len(tracks) > 0 && a.importCursor < len(a.importSelected) {
			a.importSelected[a.importCursor] = !a.importSelected[a.importCursor]
		}
	case "a":
		allSelected := true
		for _, sel := range a.importSelected {
			if !sel {
				allSelected = false
				break
			}
		}
		target := !allSelected
		for i := range a.importSelected {
			a.importSelected[i] = target
		}
	case "e":
		a.importSaveToPlaylist = true
		a.importEditingPLName = true
		a.importPLNameInput.Focus()
	case "t":
		a.importSaveToPlaylist = !a.importSaveToPlaylist
	case "enter":
		var inputs []library.SongInput
		for i, t := range tracks {
			if i < len(a.importSelected) && a.importSelected[i] {
				inputs = append(inputs, library.SongInput{
					Title:    t.Title,
					Artist:   t.Artist,
					Album:    t.Album,
					Genre:    online.TrackGenre(t),
					FilePath: t.StreamURL,
					Duration: t.Duration,
				})
			}
		}
		if len(inputs) == 0 {
			return a, a.setStatus("Select at least one track to import", true)
		}

		plName := strings.TrimSpace(a.importPLNameInput.Value())
		if plName == "" {
			plName = a.importResult.PlaylistName
		}
		res, err := a.lib.ImportBatch(plName, a.importSaveToPlaylist, inputs)
		if err != nil {
			return a, a.setStatus("Import error: "+err.Error(), true)
		}

		var status string
		if a.importSaveToPlaylist && res.Playlist != nil {
			status = fmt.Sprintf("Imported %d new tracks into '%s'", res.AddedCount, res.Playlist.Name)
			if res.SkippedCount > 0 {
				status += fmt.Sprintf(" (%d already in library)", res.SkippedCount)
			}
			a.activePlaylistID = res.Playlist.ID
			a.playlistDetCursor = 0
			a.screen = ScreenPlaylistDetail
		} else {
			status = fmt.Sprintf("Imported %d new tracks to library", res.AddedCount)
			if res.SkippedCount > 0 {
				status += fmt.Sprintf(" (%d already in library)", res.SkippedCount)
			}
			a.screen = ScreenLibrary
			if len(a.lib.Songs) > 0 {
				a.libCursor = len(a.lib.Songs) - 1
			}
		}
		a.importResult = nil
		return a, a.setStatus(status, false)
	case "esc", "h":
		a.screen = ScreenImport
		a.importInput.Focus()
	}
	return a, nil
}

// ── Spotify OAuth Screen ─────────────────────────────────────────────────────

func (a *App) updateSpotifyAuth(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()

	if a.spotifyAuthLoading {
		if key == "esc" {
			if a.spotifyAuthCancel != nil {
				a.spotifyAuthCancel()
			}
			a.spotifyAuthLoading = false
			a.spotifyAuthErr = "Cancelled"
		}
		return a, nil
	}

	if online.HasSpotifyAuth() {
		switch key {
		case "enter":
			a.importInput.SetValue("https://open.spotify.com/collection/tracks")
			a.screen = ScreenImport
			return a, a.startImportFetch("https://open.spotify.com/collection/tracks")
		case "d":
			_ = online.ClearSpotifyAuth()
			return a, a.setStatus("Disconnected Spotify account", false)
		case "esc", "h":
			a.screen = ScreenImport
			a.importInput.Focus()
			return a, nil
		}
		return a, nil
	}

	switch key {
	case "esc":
		a.screen = ScreenImport
		a.importInput.Focus()
		return a, nil
	case "enter":
		cid := strings.TrimSpace(a.spotifyClientIDInput.Value())
		if cid == "" {
			a.spotifyAuthErr = "Enter a Spotify Client ID (or press Esc to paste a public URL or Exportify CSV)"
			return a, nil
		}
		ctx, cancel := context.WithTimeout(context.Background(), 2*time.Minute)
		a.spotifyAuthCancel = cancel
		a.spotifyAuthLoading = true
		a.spotifyAuthErr = ""
		return a, tea.Batch(
			a.beginLoading(),
			func() tea.Msg {
				defer cancel()
				_, err := online.StartSpotifyPKCE(ctx, cid)
				return spotifyAuthDoneMsg{err: err}
			},
		)
	}

	var cmd tea.Cmd
	a.spotifyClientIDInput, cmd = a.spotifyClientIDInput.Update(msg)
	return a, cmd
}

// ── YouTube Cookies Setup Screen ──────────────────────────────────────────────

func (a *App) updateYTCookies(msg tea.KeyMsg) (tea.Model, tea.Cmd) {
	key := msg.String()
	switch key {
	case "esc":
		a.screen = ScreenImport
		a.importInput.Focus()
		return a, nil
	case "ctrl+d":
		_ = online.ClearCookiesFile()
		if a.importCookieIdx == len(cookieBrowserOptions)-1 {
			a.importCookieIdx = 0
		}
		a.ytCookiesErr = ""
		return a, a.setStatus("Cleared saved YouTube cookies.txt", false)
	case "enter":
		count, _, err := online.ParseAndSaveYouTubeCookies(a.ytCookiesInput.Value())
		if err != nil {
			a.ytCookiesErr = err.Error()
			return a, nil
		}
		a.ytCookiesErr = ""
		a.importErr = ""
		a.importCookieIdx = len(cookieBrowserOptions) - 1
		a.screen = ScreenImport
		q := strings.TrimSpace(a.importInput.Value())
		if q != "" {
			return a, tea.Batch(
				a.setStatus(fmt.Sprintf("Saved %d YouTube cookies — fetching playlist...", count), false),
				a.startImportFetch(q),
			)
		}
		a.importInput.Focus()
		return a, a.setStatus(fmt.Sprintf("Saved %d YouTube cookies! Paste a URL and press Enter", count), false)
	}

	var cmd tea.Cmd
	a.ytCookiesInput, cmd = a.ytCookiesInput.Update(msg)
	return a, cmd
}

package ui

import (
	"fmt"
	"strings"
	"time"

	"github.com/GhanshyamJha05/music-Cli/internal/library"
	"github.com/GhanshyamJha05/music-Cli/internal/online"
	"github.com/charmbracelet/lipgloss"
)

func (a *App) View() string {
	if a.isTooSmall() {
		return a.renderShell("", nil)
	}

	var mainContent string
	var hints []Hint

	switch a.screen {
	case ScreenHome:
		mainContent, hints = a.viewHome()
	case ScreenLibrary:
		mainContent, hints = a.viewLibrary()
	case ScreenSearch:
		mainContent, hints = a.viewSearch()
	case ScreenPlaylists:
		mainContent, hints = a.viewPlaylists()
	case ScreenPlaylistDetail:
		mainContent, hints = a.viewPlaylistDetail()
	case ScreenNowPlaying:
		mainContent, hints = a.viewNowPlaying()
	case ScreenAddSong:
		mainContent, hints = a.viewAddSong()
	case ScreenCreatePlaylist:
		mainContent, hints = a.viewCreatePlaylist()
	case ScreenAddToPlaylist:
		mainContent, hints = a.viewAddToPlaylist()
	case ScreenOnlineSearch:
		mainContent, hints = a.viewOnlineSearch()
	case ScreenOnlineResults:
		mainContent, hints = a.viewOnlineResults()
	case ScreenRecommended:
		mainContent, hints = a.viewRecommended()
	case ScreenImport:
		mainContent, hints = a.viewImport()
	case ScreenImportPreview:
		mainContent, hints = a.viewImportPreview()
	case ScreenSpotifyAuth:
		mainContent, hints = a.viewSpotifyAuth()
	case ScreenYTCookies:
		mainContent, hints = a.viewYTCookies()
	}

	frame := a.renderShell(mainContent, hints)

	if a.confirmKind != confirmNone {
		return a.renderWithModalOverlay(frame, a.renderConfirmModal())
	}
	if a.showThemePicker {
		return a.renderWithModalOverlay(frame, a.renderThemePicker())
	}
	if a.showPalette {
		return a.renderWithModalOverlay(frame, a.renderCommandPalette())
	}
	if a.showHelp {
		return a.renderWithModalOverlay(frame, a.renderHelpModal())
	}
	return frame
}

func (a *App) wrapWidth() int {
	w, _ := a.mainContentSize()
	return maxInt(26, w-2)
}

func (a *App) renderWrapped(style lipgloss.Style, text string) string {
	return style.Width(a.wrapWidth()).Render(text)
}

// ── Home Dashboard ────────────────────────────────────────────────────────────

type homeMenuItem struct {
	key   string
	label string
	desc  string
}

var homeMenuItems = []homeMenuItem{
	{"1", "Library", "Browse, filter, sort & play local or saved tracks"},
	{"2", "Search", "Instant search across titles, artists, albums & genres"},
	{"3", "Playlists", "Organize collections and queue entire playlists"},
	{"4", "Add Song", "Add a local MP3, WAV, or FLAC file to your library"},
	{"5", "Online Browse", "Search YouTube and stream audio directly"},
	{"6", "Recommended", "Explore curated picks across 12 genres"},
	{"7", "Import URL / Liked", "Import YouTube, YT Music & Spotify playlists or CSV/JSON"},
}

func (a *App) viewHome() (string, []Hint) {
	t := a.theme
	mainW, mainH := a.mainContentSize()

	var b strings.Builder
	b.WriteString(t.Logo(mainW) + "\n")
	b.WriteString(t.Subtitle.Render("Personal terminal music studio — local audio & online streaming") + "\n\n")

	totalSec := 0
	for _, s := range a.lib.Songs {
		totalSec += s.Duration
	}
	ytBadge := t.Muted.Render("yt-dlp " + t.Glyphs.Cross)
	if online.YtdlpAvailable() {
		ytBadge = t.Success.Render("yt-dlp " + t.Glyphs.Check)
	}
	ffBadge := t.Muted.Render("ffmpeg " + t.Glyphs.Cross)
	if online.FfmpegAvailable() {
		ffBadge = t.Success.Render("ffmpeg " + t.Glyphs.Check)
	}
	spBadge := t.Muted.Render("Spotify " + t.Glyphs.Dot)
	if online.HasSpotifyAuth() {
		spBadge = t.Success.Render("Spotify " + t.Glyphs.Check)
	}

	stats := fmt.Sprintf("%s %d tracks  %s  %d playlists  %s  %s  %s  %s  %s  %s  %s  %s",
		t.Glyphs.Note, len(a.lib.Songs), t.Glyphs.Dot,
		len(a.lib.Playlists), t.Glyphs.Dot,
		FormatTotalDuration(totalSec), t.Glyphs.Dot,
		ytBadge, t.Glyphs.Dot, ffBadge, t.Glyphs.Dot, spBadge,
	)
	b.WriteString(TruncateWidth(stats, mainW, t.Glyphs.Ellipsis) + "\n\n")

	// Interactive Launchpad inside a titled panel
	menuW := minInt(mainW, 72)
	showSideOverview := mainW >= 92 && mainH >= 18
	if showSideOverview {
		menuW = maxInt(44, (mainW*58)/100)
	}

	innerMenuW := menuW - 4
	var menuLines []string
	for i, m := range homeMenuItems {
		mark := "  "
		if i == a.homeCursor {
			mark = t.Glyphs.Arrow + " "
		}
		keyStr := "[" + m.key + "]"
		labelStr := PadRightWidth(m.label, 19)
		descMax := innerMenuW - DisplayWidth(mark) - DisplayWidth(keyStr) - 21
		descStr := ""
		if descMax >= 10 {
			descStr = " " + TruncateWidth(m.desc, descMax, t.Glyphs.Ellipsis)
		}
		if i == a.homeCursor {
			line := PadRightWidth(fmt.Sprintf("%s%s %s%s", mark, keyStr, labelStr, descStr), innerMenuW)
			menuLines = append(menuLines, t.Selected.Render(line))
		} else {
			menuLines = append(menuLines, mark+t.KeyHint.Render(keyStr)+" "+t.Title.Render(labelStr)+t.Muted.Render(descStr))
		}
	}
	launchpad := RenderTitledPanel(t, "STUDIO LAUNCHPAD", "enter open", strings.Join(menuLines, "\n"), menuW, 9, true)

	if showSideOverview {
		sideW := mainW - menuW - 2
		sidePanel := a.renderHomeSideCard(sideW, 9)
		b.WriteString(lipgloss.JoinHorizontal(lipgloss.Top, launchpad, "  ", sidePanel))
	} else {
		b.WriteString(launchpad)
		if mainH >= 24 && len(a.lib.Songs) > 0 {
			b.WriteString("\n\n")
			b.WriteString(a.renderHomeRecentList(minInt(mainW, 72), 3))
		}
	}

	hints := []Hint{
		{"↑/↓", "select"}, {"enter", "open"}, {"1-7", "jump"},
		{"T", "theme"}, {":", "cmd"}, {"?", "help"}, {"q", "quit"},
	}
	return b.String(), hints
}

func (a *App) renderHomeSideCard(width, minH int) string {
	t := a.theme
	innerW := maxInt(16, width-4)
	if len(a.lib.Songs) == 0 {
		body := strings.Join([]string{
			t.Accent.Render("Ready to spin"),
			"",
			t.Muted.Render("Add local files [4],"),
			t.Muted.Render("stream YouTube [5],"),
			t.Muted.Render("or import playlists [7]."),
		}, "\n")
		return RenderTitledPanel(t, "GET STARTED", "", body, width, minH, false)
	}

	var lines []string
	showN := minInt(5, len(a.lib.Songs))
	for i := len(a.lib.Songs) - 1; i >= len(a.lib.Songs)-showN; i-- {
		s := a.lib.Songs[i]
		dur := library.FormatDuration(s.Duration)
		txt := TruncateWidth(s.Title, maxInt(10, innerW-len(dur)-4), t.Glyphs.Ellipsis)
		lines = append(lines, t.AccentSoft.Render(t.Glyphs.Dot)+" "+PadRightWidth(txt, maxInt(10, innerW-len(dur)-3))+" "+t.Muted.Render(dur))
	}
	return RenderTitledPanel(t, "RECENTLY ADDED", fmt.Sprintf("%d total", len(a.lib.Songs)), strings.Join(lines, "\n"), width, minH, false)
}

func (a *App) renderHomeRecentList(width, count int) string {
	t := a.theme
	var lines []string
	showN := minInt(count, len(a.lib.Songs))
	for i := len(a.lib.Songs) - 1; i >= len(a.lib.Songs)-showN; i-- {
		s := a.lib.Songs[i]
		dur := library.FormatDuration(s.Duration)
		txt := TruncateWidth(s.Title+" — "+s.Artist, maxInt(14, width-14), t.Glyphs.Ellipsis)
		lines = append(lines, t.AccentSoft.Render(t.Glyphs.Dot)+" "+PadRightWidth(txt, maxInt(14, width-12))+" "+t.Muted.Render(dur))
	}
	return RenderTitledPanel(t, "RECENTLY ADDED", "", strings.Join(lines, "\n"), width, 5, false)
}

// ── Library ───────────────────────────────────────────────────────────────────

func (a *App) viewLibrary() (string, []Hint) {
	t := a.theme
	mainW, mainH := a.mainContentSize()
	songs := a.libraryViewSongs()

	var b strings.Builder
	countLabel := fmt.Sprintf("%d songs", len(a.lib.Songs))
	if strings.TrimSpace(a.libFilterInput.Value()) != "" {
		countLabel = fmt.Sprintf("%d of %d matching", len(songs), len(a.lib.Songs))
	}
	sortPill := t.BadgeMuted.Render("Sort: " + a.libSort.Label())
	b.WriteString(t.Title.Render(t.Glyphs.Note+" Library") + "  " + t.Muted.Render(countLabel) + "  " + sortPill + "\n")

	reserved := 5
	if a.libFiltering {
		boxW := minInt(mainW, 64)
		b.WriteString(t.InputFocused.Width(boxW).Render(a.libFilterInput.View()) + "\n")
		reserved += 3
	} else if q := strings.TrimSpace(a.libFilterInput.Value()); q != "" {
		b.WriteString(t.AccentSoft.Render("Filter: "+q) + "  " + t.Muted.Render("(esc clear · / edit)") + "\n")
		reserved += 2
	} else {
		b.WriteString("\n")
		reserved++
	}

	showInspector := len(songs) > 0 && mainH >= 20 && mainW >= 64
	if showInspector {
		reserved += 4
	}

	emptyTitle := "No songs in library yet"
	emptyAction := "Press [4] to add a local song, [5] to stream YouTube, or [7] to import a playlist."
	if strings.TrimSpace(a.libFilterInput.Value()) != "" {
		emptyTitle = fmt.Sprintf("No tracks match %q", a.libFilterInput.Value())
		emptyAction = "Press [esc] to clear the filter or [/] to edit your query."
	}

	vis := maxInt(3, mainH-reserved)
	b.WriteString(a.renderSongTable(songTableOpts{
		songs:       songs,
		cursor:      a.libCursor,
		nowPlaying:  a.nowPlayingSong,
		availWidth:  mainW,
		visibleRows: vis,
		sortMode:    a.libSort,
		showSort:    true,
		emptyTitle:  emptyTitle,
		emptyAction: emptyAction,
	}))

	if showInspector && a.libCursor >= 0 && a.libCursor < len(songs) {
		sel := songs[a.libCursor]
		srcType := "Local File"
		if isURL(sel.FilePath) {
			srcType = "Online Stream"
		}
		genre := sel.Genre
		if genre == "" {
			genre = "—"
		}
		added := sel.AddedAt
		if added == "" {
			added = "—"
		}
		meta := fmt.Sprintf("Source: %s  %s  Genre: %s  %s  Added: %s",
			srcType, t.Glyphs.Dot, genre, t.Glyphs.Dot, added)
		b.WriteString("\n" + RenderTitledPanel(t, "TRACK INFO", library.FormatDuration(sel.Duration), t.Muted.Render(meta), minInt(mainW, 84), 3, false))
	}

	var hints []Hint
	if a.libFiltering {
		hints = []Hint{{"type", "filter live"}, {"enter", "done"}, {"esc", "clear"}}
	} else {
		hints = []Hint{
			{"enter", "play"}, {"/", "filter"}, {"o", "sort"},
			{"z", "shuffle"}, {"space", "pause"}, {"a", "add PL"},
			{"d", "remove"}, {"?", "help"},
		}
	}
	return b.String(), hints
}

// ── Search ────────────────────────────────────────────────────────────────────

func (a *App) viewSearch() (string, []Hint) {
	t := a.theme
	mainW, mainH := a.mainContentSize()

	var b strings.Builder
	b.WriteString(t.Title.Render("Search Library") + "\n")

	boxStyle := t.InputBox
	if a.searchActive {
		boxStyle = t.InputFocused
	}
	b.WriteString(boxStyle.Width(minInt(mainW, 68)).Render(a.searchInput.View()) + "\n")
	if a.searchActive {
		b.WriteString(t.Muted.Render("Live filtering · Enter or ↓ to browse results · Esc to stop typing") + "\n\n")
	} else {
		b.WriteString(t.Muted.Render("Press [/] to type a search query") + "\n\n")
	}

	q := strings.TrimSpace(a.searchInput.Value())
	if q == "" {
		b.WriteString(RenderTitledPanel(t, "SEARCH YOUR LIBRARY", "", "\n"+t.Muted.Render("Type a song title, artist, album, or genre to filter tracks instantaneously.")+"\n", minInt(mainW, 64), 5, false))
	} else {
		vis := maxInt(3, mainH-8)
		b.WriteString(a.renderSongTable(songTableOpts{
			songs:       a.searchResults,
			cursor:      a.searchCursor,
			nowPlaying:  a.nowPlayingSong,
			availWidth:  mainW,
			visibleRows: vis,
			emptyTitle:  fmt.Sprintf("No matches for %q", q),
			emptyAction: "Press [/] to try another term or [5] to search YouTube online.",
		}))
	}

	hints := []Hint{
		{"/", "search"}, {"↑/↓", "navigate"}, {"enter", "play"},
		{"a", "add PL"}, {"esc/h", "back"}, {"?", "help"},
	}
	return b.String(), hints
}

// ── Playlists (Master-Detail Live Preview on Wide Screens) ───────────────────

func (a *App) viewPlaylists() (string, []Hint) {
	t := a.theme
	mainW, mainH := a.mainContentSize()

	var b strings.Builder
	b.WriteString(t.Title.Render("Playlists") + "  " + t.Muted.Render(fmt.Sprintf("%d collections", len(a.lib.Playlists))) + "\n\n")

	if len(a.lib.Playlists) == 0 {
		b.WriteString(RenderTitledPanel(t, "NO PLAYLISTS YET", "", "\n"+t.Muted.Render("Press [c] to create a playlist, or [i] to import from YouTube, YT Music, or Spotify.")+"\n", minInt(mainW, 66), 5, false))
		return b.String(), []Hint{{"c", "create"}, {"i", "import URL"}, {"esc/h", "back"}, {"?", "help"}}
	}

	showPreview := mainW >= 78
	listW := mainW
	if showPreview {
		listW = maxInt(34, (mainW*44)/100)
	}
	previewW := mainW - listW - 2

	innerListW := listW - 4
	nameW := maxInt(12, innerListW-16)
	var listLines []string
	vis := maxInt(4, mainH-7)
	start := maxInt(0, a.playlistCursor-vis/2)
	end := minInt(len(a.lib.Playlists), start+vis)
	if end-start < vis && start > 0 {
		start = maxInt(0, end-vis)
	}

	for i := start; i < end; i++ {
		pl := a.lib.Playlists[i]
		mark := "  "
		if i == a.playlistCursor {
			mark = t.Glyphs.Arrow + " "
		}
		cnt := fmt.Sprintf("%3d", len(pl.SongIDs))
		name := PadRightWidth(TruncateWidth(pl.Name, nameW, t.Glyphs.Ellipsis), nameW)
		row := PadRightWidth(fmt.Sprintf("%s%s %s trk", mark, name, cnt), innerListW)
		if i == a.playlistCursor {
			listLines = append(listLines, t.Selected.Render(row))
		} else {
			listLines = append(listLines, t.Body.Render(row))
		}
	}

	listPanel := RenderTitledPanel(t, "COLLECTIONS", fmt.Sprintf("%d/%d", a.playlistCursor+1, len(a.lib.Playlists)), strings.Join(listLines, "\n"), listW, maxInt(8, minInt(mainH-4, 16)), true)

	if showPreview && a.playlistCursor >= 0 && a.playlistCursor < len(a.lib.Playlists) {
		selPL := a.lib.Playlists[a.playlistCursor]
		plSongs := a.lib.GetPlaylistSongs(selPL.ID)
		totalSec := 0
		for _, s := range plSongs {
			totalSec += s.Duration
		}
		innerPrevW := previewW - 4
		var prevLines []string
		if len(plSongs) == 0 {
			prevLines = append(prevLines, "", t.Muted.Render("Empty playlist. Press [Enter] to open."))
		} else {
			maxShow := minInt(len(plSongs), maxInt(4, vis))
			for idx := 0; idx < maxShow; idx++ {
				s := plSongs[idx]
				dur := library.FormatDuration(s.Duration)
				lbl := TruncateWidth(fmt.Sprintf("%2d. %s — %s", idx+1, s.Title, s.Artist), maxInt(12, innerPrevW-len(dur)-2), t.Glyphs.Ellipsis)
				prevLines = append(prevLines, PadRightWidth(lbl, maxInt(12, innerPrevW-len(dur)-1))+" "+t.Muted.Render(dur))
			}
			if len(plSongs) > maxShow {
				prevLines = append(prevLines, t.Subtle.Render(fmt.Sprintf("   ... and %d more tracks", len(plSongs)-maxShow)))
			}
		}
		prevPanel := RenderTitledPanel(t, "PREVIEW: "+selPL.Name, FormatTotalDuration(totalSec), strings.Join(prevLines, "\n"), previewW, maxInt(8, minInt(mainH-4, 16)), false)
		b.WriteString(lipgloss.JoinHorizontal(lipgloss.Top, listPanel, "  ", prevPanel))
	} else {
		b.WriteString(listPanel)
	}

	hints := []Hint{
		{"↑/↓", "navigate"}, {"enter", "open"}, {"c", "create"},
		{"i", "import URL"}, {"d", "delete"}, {"?", "help"},
	}
	return b.String(), hints
}

// ── Playlist Detail ───────────────────────────────────────────────────────────

func (a *App) viewPlaylistDetail() (string, []Hint) {
	t := a.theme
	mainW, mainH := a.mainContentSize()
	pl, ok := a.lib.FindPlaylistByID(a.activePlaylistID)
	if !ok {
		return t.Muted.Render("No playlist selected."), []Hint{{"esc/h", "back"}}
	}

	songs := a.lib.GetPlaylistSongs(pl.ID)
	totalSec := 0
	for _, s := range songs {
		totalSec += s.Duration
	}

	var b strings.Builder
	b.WriteString(t.Muted.Render("Playlists "+t.Glyphs.Arrow+" ") + t.Title.Render(pl.Name) + "  " +
		t.Muted.Render(fmt.Sprintf("%d songs %s %s", len(songs), t.Glyphs.Dot, FormatTotalDuration(totalSec))) + "\n\n")

	vis := maxInt(3, mainH-5)
	b.WriteString(a.renderSongTable(songTableOpts{
		songs:       songs,
		cursor:      a.playlistDetCursor,
		nowPlaying:  a.nowPlayingSong,
		availWidth:  mainW,
		visibleRows: vis,
		emptyTitle:  "Playlist is empty",
		emptyAction: "Go to [1] Library and press [a] on any track to add it here.",
	}))

	hints := []Hint{
		{"enter", "play"}, {"space", "pause"}, {"z", "shuffle"},
		{"K/J", "reorder"}, {"r", "loop"}, {"d", "remove"}, {"esc/h", "back"},
	}
	return b.String(), hints
}

// ── Now Playing Studio ────────────────────────────────────────────────────────

type nowPlayingGeometry struct {
	mainW         int
	mainH         int
	showQueueSide bool
	playerW       int
	queueW        int
	cardInnerW    int
	vizRows       int
	vizW          int
	elapsedStr    string
	totalStr      string
	pct           float64
	barW          int
	topRow        string
	vizBlock      string
	progLine      string
	scrubberX     int
	scrubberY     int
}

func (a *App) computeNowPlayingGeometry() nowPlayingGeometry {
	t := a.theme
	mainW, mainH := a.mainContentSize()
	song := a.nowPlayingSong
	playing := a.pl.IsPlaying()
	metrics := a.pl.AudioMetrics()

	showQueueSide := mainW >= 88 && len(a.queueSongs) > 1
	playerW := mainW
	queueW := 0
	if showQueueSide {
		queueW = minInt(36, mainW/3)
		playerW = mainW - queueW - 2
	}

	cardInnerW := maxInt(24, playerW-4)

	elapsed := a.pl.Elapsed()
	var pct float64
	if song.Duration > 0 {
		pct = elapsed.Seconds() / float64(song.Duration)
		if pct > 1 {
			pct = 1
		}
	}
	elapsedStr := fmt.Sprintf("%d:%02d", int(elapsed.Minutes()), int(elapsed.Seconds())%60)
	totalStr := library.FormatDuration(song.Duration)

	stateLabel := t.Glyphs.Stop + " STOPPED"
	if playing {
		stateLabel = t.Glyphs.Play + " PLAYING"
	} else if a.pl.IsPaused() {
		stateLabel = t.Glyphs.Pause + " PAUSED"
	}

	shufBadge := t.Muted.Render(t.Glyphs.ShuffleOff)
	if a.shuffleMode {
		shufBadge = t.AccentSoft.Render(t.Glyphs.ShuffleOn)
	}
	loopStr := t.Muted.Render(t.Glyphs.LoopOff)
	switch a.loopMode {
	case LoopAll:
		loopStr = t.Success.Render(t.Glyphs.LoopAll)
	case LoopOne:
		loopStr = t.Warning.Render(t.Glyphs.LoopOne)
	}

	artBox := ""
	switch a.deckMode {
	case DeckCassette:
		if cardInnerW >= 54 {
			artBox = t.CassetteDeck(song.Title, pct, a.vizFrame, playing)
		}
	case DeckVinyl:
		if cardInnerW >= 46 {
			artBox = t.TurntableDeck(pct, a.vizFrame, playing)
		}
	default:
		if cardInnerW >= 42 {
			artBox = t.CoverArt(song.Title, song.Artist, a.vizFrame, playing)
		}
	}

	metaW := cardInnerW
	if artBox != "" {
		metaW = maxInt(14, cardInnerW-DisplayWidth(artBox)-3)
	}

	var meta strings.Builder
	meta.WriteString(t.BadgeAccent.Render(stateLabel) + "  " + shufBadge + "  " + loopStr)
	if a.onlineLoading {
		meta.WriteString("  " + a.spinnerView())
	}
	meta.WriteString("\n\n")
	meta.WriteString(t.Title.Render(TruncateWidth(song.Title, metaW, t.Glyphs.Ellipsis)) + "\n")
	artistLine := song.Artist
	if artistLine == "" {
		artistLine = "Unknown Artist"
	}
	meta.WriteString(t.AccentSoft.Render(TruncateWidth(artistLine, metaW, t.Glyphs.Ellipsis)) + "\n")
	if song.Album != "" {
		meta.WriteString(t.Muted.Render(TruncateWidth(song.Album, metaW, t.Glyphs.Ellipsis)) + "\n")
	}
	if song.Genre != "" {
		meta.WriteString(t.Subtle.Render("["+TruncateWidth(song.Genre, maxInt(8, metaW-2), t.Glyphs.Ellipsis)+"]") + "\n")
	}

	topRow := meta.String()
	if artBox != "" {
		topRow = lipgloss.JoinHorizontal(lipgloss.Center, artBox, "   ", meta.String())
	}

	vizRows := 4
	if mainH < 21 {
		vizRows = 2
	} else if mainH >= 28 {
		vizRows = 5
	}
	if a.vizMode == VizMinimal {
		vizRows = 1
	}
	vizW := clampInt(cardInnerW-2, 16, 56)
	vizBlock := t.SpectrumVisualizer(vizW, vizRows, a.vizFrame, playing, a.vizMode, metrics)

	barW := maxInt(10, cardInnerW-DisplayWidth(elapsedStr)-DisplayWidth(totalStr)-4)
	progLine := t.AccentSoft.Render(elapsedStr) + "  " + t.WaveformScrubber(song.Title, song.Artist, pct, barW) + "  " + t.Muted.Render(totalStr)

	// Exact screen coordinates for click-to-seek on the WaveformScrubber
	originX := 1
	originY := 4 // header (2) + topNav (2)
	if a.isWideLayout() {
		originX = sidebarWidth + 1
		originY = 2 // header (2)
	}
	topRowH := lipgloss.Height(topRow)
	vizH := lipgloss.Height(vizBlock)
	scrubberX := originX + 2 + DisplayWidth(elapsedStr) + 2
	scrubberY := originY + 1 + topRowH + 1 + vizH + 1

	return nowPlayingGeometry{
		mainW:         mainW,
		mainH:         mainH,
		showQueueSide: showQueueSide,
		playerW:       playerW,
		queueW:        queueW,
		cardInnerW:    cardInnerW,
		vizRows:       vizRows,
		vizW:          vizW,
		elapsedStr:    elapsedStr,
		totalStr:      totalStr,
		pct:           pct,
		barW:          barW,
		topRow:        topRow,
		vizBlock:      vizBlock,
		progLine:      progLine,
		scrubberX:     scrubberX,
		scrubberY:     scrubberY,
	}
}

func (a *App) viewNowPlaying() (string, []Hint) {
	t := a.theme
	mainW, _ := a.mainContentSize()

	var b strings.Builder
	if a.nowPlayingSong == nil {
		if a.onlineLoading {
			elapsed := ""
			if !a.loadingSince.IsZero() {
				secs := int(time.Since(a.loadingSince).Seconds())
				if secs >= 1 {
					elapsed = fmt.Sprintf(" (%ds)", secs)
				}
			}
			card := RenderTitledPanel(t, "STREAMING", "yt-dlp", "\n"+a.spinnerView()+" "+t.Warning.Render("Downloading stream"+elapsed+"...")+"\n\n"+t.Muted.Render("Audio will start automatically once cached.")+"\n", minInt(mainW, 64), 7, true)
			b.WriteString(card)
			return b.String(), []Hint{{"esc", "cancel"}}
		}
		if a.playErr != "" {
			cardW := minInt(mainW, 70)
			errBody := "\n" + t.Error.Width(maxInt(20, cardW-6)).Render(t.Glyphs.Cross+" "+a.playErr) + "\n\n" +
				t.Muted.Render("Press [r] to retry, [>] for next track, or [7] to update cookies.") + "\n"
			b.WriteString(RenderTitledPanel(t, "PLAYBACK ERROR", "", errBody, cardW, 7, true))
			return b.String(), []Hint{{"r", "retry"}, {">", "next track"}, {"7", "import/cookies"}, {"esc/h", "back"}}
		}
		card := RenderTitledPanel(t, "NOW PLAYING STUDIO", "", "\n"+t.Title.Render("Nothing playing")+"\n\n"+t.Muted.Render("Pick a song from [1] Library, [5] Online Browse, or [6] Recommended.")+"\n", minInt(mainW, 64), 7, false)
		b.WriteString(card)
		return b.String(), []Hint{{"1", "library"}, {"5", "online"}, {"esc/h", "back"}, {"?", "help"}}
	}

	g := a.computeNowPlayingGeometry()
	playing := a.pl.IsPlaying()
	metrics := a.pl.AudioMetrics()

	vol := a.pl.GetVolume()
	volPct := int(vol * 100)
	volLine := t.KeyHint.Render("VOL") + " " + t.VolumeBar(vol, clampInt(g.cardInnerW/5, 8, 16)) + " " + t.Muted.Render(fmt.Sprintf("%3d%%", volPct)) +
		"   " + t.KeyHint.Render("[v]") + " " + t.Muted.Render(a.vizMode.Label()) +
		"   " + t.KeyHint.Render("[c]") + " " + t.Muted.Render(a.deckMode.Label())

	vuBarW := clampInt(g.cardInnerW/6, 6, 14)
	vuLine := t.VUMeter(metrics, playing, vuBarW)

	cardBody := strings.Join([]string{
		g.topRow,
		"",
		g.vizBlock,
		"",
		g.progLine,
		"",
		volLine,
		vuLine,
	}, "\n")

	rightMeta := ""
	if len(a.queueSongs) > 1 {
		rightMeta = fmt.Sprintf("Track %d/%d", a.queueIndex+1, len(a.queueSongs))
	}
	playerCard := RenderTitledPanel(t, "NOW PLAYING STUDIO", rightMeta, cardBody, g.playerW, 15, true)

	if g.showQueueSide {
		queueCard := a.renderUpNextPanel(g.queueW, lipgloss.Height(playerCard))
		b.WriteString(lipgloss.JoinHorizontal(lipgloss.Top, playerCard, "  ", queueCard))
	} else {
		b.WriteString(playerCard)
		if len(a.queueSongs) > 1 && g.mainH >= 23 {
			b.WriteString("\n" + a.renderCompactUpNext(g.mainW))
		}
	}

	hints := []Hint{
		{"space/p", "pause"}, {"</>", "prev/next"}, {"z", "shuffle"},
		{"r", "loop"}, {"v", "viz"}, {"c", "deck"}, {"←/→", "±5s"}, {"?", "help"},
	}
	return b.String(), hints
}

func (a *App) renderUpNextPanel(width, targetHeight int) string {
	t := a.theme
	innerW := maxInt(12, width-4)
	vis := maxInt(4, targetHeight-3)

	cur := clampCursor(a.queueCursor, len(a.queueSongs))
	start := maxInt(0, cur-vis/2)
	end := minInt(len(a.queueSongs), start+vis)
	if end-start < vis && start > 0 {
		start = maxInt(0, end-vis)
	}

	var lines []string
	for i := start; i < end; i++ {
		s := a.queueSongs[i]
		mark := "  "
		if i == a.queueIndex {
			mark = t.Glyphs.Note + " "
		} else if i == cur {
			mark = t.Glyphs.Arrow + " "
		}
		txt := TruncateWidth(fmt.Sprintf("%d. %s", i+1, s.Title), innerW-2, t.Glyphs.Ellipsis)
		row := PadRightWidth(mark+txt, innerW)
		if i == cur {
			lines = append(lines, t.Selected.Render(row))
		} else if i == a.queueIndex {
			lines = append(lines, t.PlayingRow.Render(row))
		} else if i < a.queueIndex {
			lines = append(lines, t.Subtle.Render(row))
		} else {
			lines = append(lines, t.Body.Render(row))
		}
	}
	return RenderTitledPanel(t, "QUEUE", fmt.Sprintf("%d/%d", a.queueIndex+1, len(a.queueSongs)), strings.Join(lines, "\n"), width, targetHeight, false)
}

func (a *App) renderCompactUpNext(maxW int) string {
	t := a.theme
	var lines []string
	count := 0
	for i := a.queueIndex + 1; i < len(a.queueSongs) && count < 2; i++ {
		s := a.queueSongs[i]
		line := fmt.Sprintf("  %d. %s — %s", i+1, s.Title, s.Artist)
		lines = append(lines, t.Muted.Render(TruncateWidth(line, maxW-4, t.Glyphs.Ellipsis)))
		count++
	}
	if count == 0 {
		lines = append(lines, t.Subtle.Render("  End of queue"))
	}
	return RenderTitledPanel(t, "UP NEXT", fmt.Sprintf("%d/%d", a.queueIndex+1, len(a.queueSongs)), strings.Join(lines, "\n"), minInt(maxW, 74), 4, false)
}

// ── Add Song Form ─────────────────────────────────────────────────────────────

func (a *App) viewAddSong() (string, []Hint) {
	t := a.theme
	mainW, _ := a.mainContentSize()

	var b strings.Builder
	b.WriteString(t.Title.Render("+ Add Song") + "\n")
	b.WriteString(t.Subtitle.Render("Add a local .mp3, .wav, or .flac file to your library") + "\n\n")

	labels := []string{
		"Title (required)",
		"Artist",
		"Album",
		"Genre",
		"File Path (required)",
		"Duration in seconds (auto-detected if blank)",
	}

	formW := minInt(mainW, 74)
	for i, f := range a.addSongFields {
		lbl := labels[i]
		if i == a.addSongFocus {
			b.WriteString(t.Accent.Render(t.Glyphs.Arrow+" "+lbl) + "\n")
		} else {
			b.WriteString(t.Muted.Render("  "+lbl) + "\n")
		}
		b.WriteString("  " + f.View() + "\n")
		if i < len(a.addSongFields)-1 {
			b.WriteString(t.Divider.Render("  "+strings.Repeat(t.Glyphs.BoxBorder.Top, minInt(formW-4, 52))) + "\n")
		}
	}

	hints := []Hint{
		{"tab/↓", "next"}, {"s-tab/↑", "prev"}, {"enter", "next / submit"}, {"esc", "cancel"},
	}
	return b.String(), hints
}

// ── Create Playlist ───────────────────────────────────────────────────────────

func (a *App) viewCreatePlaylist() (string, []Hint) {
	t := a.theme
	mainW, _ := a.mainContentSize()

	var b strings.Builder
	b.WriteString(t.Title.Render("+ Create Playlist") + "\n\n")
	b.WriteString(t.KeyHint.Render("Playlist Name") + "\n")
	b.WriteString(t.InputFocused.Width(minInt(mainW, 60)).Render(a.createPLInput.View()) + "\n")

	return b.String(), []Hint{{"enter", "create"}, {"esc", "cancel"}}
}

// ── Add to Playlist ───────────────────────────────────────────────────────────

func (a *App) viewAddToPlaylist() (string, []Hint) {
	t := a.theme
	mainW, mainH := a.mainContentSize()

	var b strings.Builder
	b.WriteString(t.Title.Render("Add to Playlist") + "\n\n")

	if len(a.lib.Playlists) == 0 {
		b.WriteString(RenderTitledPanel(t, "NO PLAYLISTS", "", "\n"+t.Muted.Render("Go to [3] Playlists and press [c] to create one first.")+"\n", minInt(mainW, 60), 5, false))
	} else {
		rowW := minInt(mainW, 56)
		vis := maxInt(3, mainH-5)
		start := maxInt(0, a.addToPLCursor-vis/2)
		end := minInt(len(a.lib.Playlists), start+vis)
		for i := start; i < end; i++ {
			pl := a.lib.Playlists[i]
			mark := "  "
			if i == a.addToPLCursor {
				mark = t.Glyphs.Arrow + " "
			}
			name := PadRightWidth(TruncateWidth(pl.Name, rowW-14, t.Glyphs.Ellipsis), rowW-14)
			cnt := PadLeftWidth(fmt.Sprintf("%d songs", len(pl.SongIDs)), 10)
			line := PadRightWidth(mark+name+" "+cnt, rowW)
			if i == a.addToPLCursor {
				b.WriteString(t.Selected.Render(line) + "\n")
			} else {
				b.WriteString(t.Body.Render(line) + "\n")
			}
		}
	}

	return b.String(), []Hint{{"↑/↓", "navigate"}, {"enter", "add"}, {"esc/h", "cancel"}}
}

// ── Online Search ─────────────────────────────────────────────────────────────

func (a *App) viewOnlineSearch() (string, []Hint) {
	t := a.theme
	mainW, _ := a.mainContentSize()

	var b strings.Builder
	b.WriteString(t.Title.Render("Online Browse") + "\n")
	b.WriteString(t.Subtitle.Render("Stream from YouTube via yt-dlp or paste a YouTube / Spotify URL") + "\n\n")

	boxStyle := t.InputBox
	if a.onlineInput.Focused() {
		boxStyle = t.InputFocused
	}
	b.WriteString(boxStyle.Width(minInt(mainW, 72)).Render(a.onlineInput.View()) + "\n\n")

	tipBody := strings.Join([]string{
		t.Muted.Render(t.Glyphs.Dot + " Search by song title, artist, or lyrics"),
		t.Muted.Render(t.Glyphs.Dot + " Paste any YouTube / Spotify playlist URL to jump straight to Import"),
		t.Muted.Render(t.Glyphs.Dot + " Press [s] or [a] on any result to save it to your Library"),
	}, "\n")
	b.WriteString(RenderTitledPanel(t, "TIPS", "yt-dlp", tipBody, minInt(mainW, 72), 5, false))

	hints := []Hint{{"enter", "search"}, {"/", "focus input"}, {"esc/h", "back"}, {"?", "help"}}
	return b.String(), hints
}

// ── Online Results ────────────────────────────────────────────────────────────

func (a *App) viewOnlineResults() (string, []Hint) {
	t := a.theme
	mainW, mainH := a.mainContentSize()

	var b strings.Builder
	b.WriteString(t.Title.Render("Online Results") + "\n")

	if a.onlineLoading {
		elapsed := ""
		if !a.loadingSince.IsZero() {
			secs := int(time.Since(a.loadingSince).Seconds())
			if secs >= 1 {
				elapsed = fmt.Sprintf(" (%ds)", secs)
			}
		}
		b.WriteString("\n" + RenderTitledPanel(t, "LOADING", "yt-dlp", "\n"+a.spinnerView()+" "+t.Warning.Render("Searching / buffering"+elapsed+"...")+"\n\n"+t.Muted.Render("Downloads typically finish in a few seconds.")+"\n", minInt(mainW, 64), 6, true))
		return b.String(), []Hint{{"esc", "cancel"}}
	}

	if a.onlineErr != "" {
		b.WriteString("\n" + RenderTitledPanel(t, "ERROR", "", "\n"+t.Error.Render(t.Glyphs.Cross+" "+a.onlineErr)+"\n\n"+t.Muted.Render("Press [h] or [esc] to edit your query.")+"\n", minInt(mainW, 68), 6, false))
		return b.String(), []Hint{{"esc/h", "back"}}
	}

	b.WriteString(t.Muted.Render(fmt.Sprintf("%d tracks found", len(a.onlineResults))) + "\n\n")
	if len(a.onlineResults) == 0 {
		b.WriteString(RenderTitledPanel(t, "NO RESULTS", "", "\n"+t.Muted.Render("Try a different search query.")+"\n", minInt(mainW, 60), 5, false))
		return b.String(), []Hint{{"esc/h", "back"}}
	}

	b.WriteString(a.renderOnlineTrackTable(a.onlineResults, a.onlineCursor, mainW, maxInt(3, mainH-6), t.AccentColor))

	hints := []Hint{
		{"↑/↓", "navigate"}, {"enter", "stream & play"},
		{"s/a", "save to library"}, {"n", "player"}, {"esc/h", "back"}, {"?", "help"},
	}
	return b.String(), hints
}

func (a *App) renderOnlineTrackTable(tracks []online.OnlineTrack, cursor, mainW, vis int, accentColor lipgloss.TerminalColor) string {
	t := a.theme
	showStatus := mainW >= 72
	markW := 2
	numW := 4
	durW := 6
	statW := 0
	if showStatus {
		statW = 8
	}
	gutters := 6
	if showStatus {
		gutters += 2
	}
	remain := maxInt(18, mainW-(markW+numW+durW+statW+gutters))
	titleW := maxInt(10, int(float64(remain)*0.60))
	artistW := maxInt(8, remain-titleW)

	hdr := fmt.Sprintf("  %s %s %s %s",
		PadRightWidth("#", numW),
		PadRightWidth("TITLE", titleW),
		PadRightWidth("ARTIST", artistW),
		PadLeftWidth("TIME", durW),
	)
	if showStatus {
		hdr += "  " + PadRightWidth("LIB", statW)
	}
	divW := minInt(mainW, DisplayWidth(hdr)+2)

	var b strings.Builder
	b.WriteString(t.TableHeader.Render(hdr) + "\n")
	b.WriteString(t.Divider.Render(strings.Repeat(t.Glyphs.BoxBorder.Top, divW)) + "\n")

	start := maxInt(0, cursor-vis/2)
	end := minInt(len(tracks), start+vis)
	if end-start < vis && start > 0 {
		start = maxInt(0, end-vis)
	}

	accentStyle := t.PlayingRow
	if !t.NoColor {
		accentStyle = lipgloss.NewStyle().Foreground(accentColor).Bold(true)
	}

	for i := start; i < end; i++ {
		tr := tracks[i]
		isSelected := i == cursor
		isPlaying := a.nowPlayingSong != nil && a.nowPlayingSong.Title == tr.Title && a.nowPlayingSong.Artist == tr.Artist

		mark := "  "
		if isPlaying {
			mark = t.Glyphs.Note + " "
		} else if isSelected {
			mark = t.Glyphs.Arrow + " "
		}

		row := fmt.Sprintf("%s%s %s %s %s",
			mark,
			PadRightWidth(fmt.Sprintf("%2d.", i+1), numW),
			PadRightWidth(TruncateWidth(tr.Title, titleW, t.Glyphs.Ellipsis), titleW),
			PadRightWidth(TruncateWidth(tr.Artist, artistW, t.Glyphs.Ellipsis), artistW),
			PadLeftWidth(library.FormatDuration(tr.Duration), durW),
		)
		if showStatus {
			saved := " "
			if a.lib.SongExists(tr.StreamURL, tr.Title, tr.Artist) {
				saved = t.Glyphs.Check + " saved"
			}
			row += "  " + PadRightWidth(saved, statW)
		}
		row = PadRightWidth(row, divW)

		if isSelected {
			b.WriteString(t.Selected.Render(row) + "\n")
		} else if isPlaying {
			b.WriteString(accentStyle.Render(row) + "\n")
		} else {
			b.WriteString(t.Body.Render(row) + "\n")
		}
	}
	return b.String()
}

// ── Recommended ───────────────────────────────────────────────────────────────

func (a *App) viewRecommended() (string, []Hint) {
	t := a.theme
	mainW, mainH := a.mainContentSize()
	var b strings.Builder

	if a.recActiveGenre != nil {
		g := a.recActiveGenre
		genreColor := lipgloss.TerminalColor(lipgloss.Color(g.Color))
		if t.NoColor {
			genreColor = lipgloss.NoColor{}
		}
		header := t.Title.Render(g.Emoji + "  " + g.Name)
		if !t.NoColor {
			header = lipgloss.NewStyle().Bold(true).Foreground(genreColor).Render(g.Emoji + "  " + g.Name)
		}
		b.WriteString(header + "\n")

		if a.recLoading {
			elapsed := ""
			if !a.loadingSince.IsZero() {
				secs := int(time.Since(a.loadingSince).Seconds())
				if secs >= 1 {
					elapsed = fmt.Sprintf(" (%ds)", secs)
				}
			}
			b.WriteString("\n" + RenderTitledPanel(t, "DISCOVERING", g.Name, "\n"+a.spinnerView()+" "+t.Warning.Render("Fetching "+g.Name+" picks via yt-dlp"+elapsed+"...")+"\n\n"+t.Muted.Render("Loading live recommendations.")+"\n", minInt(mainW, 64), 6, true))
			return b.String(), []Hint{{"esc", "cancel"}}
		}

		if a.recErr != "" {
			b.WriteString("\n" + RenderTitledPanel(t, "ERROR", "", "\n"+t.Error.Render(t.Glyphs.Cross+" "+a.recErr)+"\n", minInt(mainW, 68), 5, false))
			return b.String(), []Hint{{"b/esc", "genres"}, {"h", "home"}}
		}

		if len(a.recResults) == 0 {
			b.WriteString("\n" + t.Muted.Render("No results found."))
			return b.String(), []Hint{{"b/esc", "genres"}}
		}

		b.WriteString(t.Muted.Render(fmt.Sprintf("%d curated tracks", len(a.recResults))) + "\n\n")
		b.WriteString(a.renderOnlineTrackTable(a.recResults, a.recResCursor, mainW, maxInt(3, mainH-6), genreColor))

		hints := []Hint{
			{"↑/↓", "navigate"}, {"enter", "stream & play"},
			{"s/a", "save"}, {"b/esc", "genres"}, {"h", "home"}, {"?", "help"},
		}
		return b.String(), hints
	}

	b.WriteString(t.Title.Render("Recommended Genres") + "\n")
	b.WriteString(t.Subtitle.Render("Curated live picks from YouTube — pick a vibe") + "\n\n")

	cols := 2
	if mainW >= 96 {
		cols = 3
	} else if mainW < 56 {
		cols = 1
	}

	cellW := clampInt((mainW-(cols-1)*2)/cols, 18, 30)

	genres := online.Genres
	for i := 0; i < len(genres); i += cols {
		var rowCells []string
		for c := 0; c < cols && i+c < len(genres); c++ {
			idx := i + c
			g := genres[idx]
			label := g.Emoji + " " + g.Name
			if t.Glyphs.ASCII {
				label = g.Name
			}
			label = TruncateWidth(label, cellW-4, t.Glyphs.Ellipsis)

			if idx == a.recCursor {
				cellStyle := t.Selected.Width(cellW).Padding(0, 1)
				if !t.NoColor {
					cellStyle = lipgloss.NewStyle().
						Foreground(t.SelectedFgColor).
						Background(lipgloss.Color(g.Color)).
						Bold(true).
						Width(cellW).
						Padding(0, 1)
				}
				rowCells = append(rowCells, cellStyle.Render(t.Glyphs.Arrow+" "+label))
			} else {
				cellStyle := t.Body.Width(cellW).Padding(0, 1).
					Border(lipgloss.NormalBorder(), false, false, false, true).
					BorderForeground(t.BorderColor)
				if !t.NoColor {
					cellStyle = lipgloss.NewStyle().
						Foreground(lipgloss.Color(g.Color)).
						Width(cellW).
						Padding(0, 1).
						Border(lipgloss.NormalBorder(), false, false, false, true).
						BorderForeground(lipgloss.Color(g.Color))
				}
				rowCells = append(rowCells, cellStyle.Render("  "+label))
			}
		}
		b.WriteString(lipgloss.JoinHorizontal(lipgloss.Top, rowCells...) + "\n\n")
	}

	hints := []Hint{{"↑/↓", "navigate"}, {"enter", "load picks"}, {"n", "player"}, {"esc/h", "home"}, {"?", "help"}}
	return b.String(), hints
}

// ── Import URL / Playlist / Liked Music ──────────────────────────────────────

func (a *App) viewImport() (string, []Hint) {
	t := a.theme
	mainW, _ := a.mainContentSize()

	var b strings.Builder
	b.WriteString(t.Title.Render("Import Playlist / Liked Music") + "\n")
	b.WriteString(t.Subtitle.Render("YouTube, YouTube Music, Spotify URLs, or Exportify CSV / JSON") + "\n\n")

	if a.importLoading {
		elapsed := ""
		if !a.loadingSince.IsZero() {
			secs := int(time.Since(a.loadingSince).Seconds())
			if secs >= 1 {
				elapsed = fmt.Sprintf(" (%ds)", secs)
			}
		}
		b.WriteString(RenderTitledPanel(t, "IMPORTING", "", "\n"+a.spinnerView()+" "+t.Warning.Render("Fetching playlist metadata"+elapsed+"...")+"\n\n"+t.Muted.Render("Reading track list without downloading audio yet.")+"\n", minInt(mainW, 64), 6, true))
		return b.String(), []Hint{{"esc", "cancel"}}
	}

	b.WriteString(t.KeyHint.Render("URL or File Path") + "\n")
	b.WriteString(t.InputFocused.Width(minInt(mainW, 74)).Render(a.importInput.View()) + "\n\n")

	spotifyStatus := t.Muted.Render("Not connected (public URLs & CSV/JSON work without login)")
	if online.HasSpotifyAuth() {
		spotifyStatus = t.Success.Render("Connected " + t.Glyphs.Check + " (Liked Songs & private playlists enabled)")
	}
	b.WriteString(t.KeyHint.Render("YouTube Cookies: ") + t.Body.Render(a.currentCookieLabel()) + "\n")
	b.WriteString(t.KeyHint.Render("Spotify Account: ") + spotifyStatus + "\n\n")

	if a.importErr != "" {
		b.WriteString(a.renderWrapped(t.Error, t.Glyphs.Cross+" "+a.importErr) + "\n\n")
	}

	guideBody := strings.Join([]string{
		t.Muted.Render(t.Glyphs.Dot + " YouTube / YT Music playlist or track URL"),
		t.Muted.Render(t.Glyphs.Dot + " YT Music Liked Music: [ctrl+l] quick-fills list=LM, [ctrl+k] sets cookies"),
		t.Muted.Render(t.Glyphs.Dot + " Spotify playlist/album/track URL, Exportify .csv, or [ctrl+o] OAuth"),
	}, "\n")
	b.WriteString(RenderTitledPanel(t, "SUPPORTED SOURCES", "", guideBody, minInt(mainW, 74), 5, false))

	hints := []Hint{
		{"enter", "fetch"}, {"tab", "cookies"}, {"ctrl+l", "YT Liked"},
		{"ctrl+k", "YT cookies"}, {"ctrl+o", "Spotify"}, {"esc", "back"},
	}
	return b.String(), hints
}

func (a *App) viewImportPreview() (string, []Hint) {
	t := a.theme
	mainW, mainH := a.mainContentSize()
	if a.importResult == nil {
		return t.Muted.Render("No import data."), []Hint{{"esc", "back"}}
	}

	res := a.importResult
	var b strings.Builder
	b.WriteString(t.Title.Render("Import Preview") + "  " + t.BadgeAccent.Render(importSourceLabel(res.Source)) + "\n")

	if a.importSaveToPlaylist {
		if a.importEditingPLName {
			b.WriteString(t.KeyHint.Render("Playlist Name: ") + a.importPLNameInput.View() + "  " + t.Muted.Render("(enter to confirm)") + "\n")
		} else {
			plName := strings.TrimSpace(a.importPLNameInput.Value())
			if plName == "" {
				plName = res.PlaylistName
			}
			modeHint := "(new playlist)"
			if _, exists := a.lib.FindPlaylistByName(plName); exists {
				modeHint = "(merge into existing)"
			}
			b.WriteString(t.KeyHint.Render("Playlist: ") + t.Title.Render(plName) + "  " + t.Muted.Render(modeHint) + "\n")
		}
	} else {
		b.WriteString(t.KeyHint.Render("Destination: ") + t.Muted.Render("Library only (no playlist)") + "\n")
	}

	selectedCount := 0
	alreadyCount := 0
	songs := make([]library.Song, len(res.Tracks))
	selMap := make(map[int]bool, len(res.Tracks))
	for i, tr := range res.Tracks {
		if i < len(a.importSelected) && a.importSelected[i] {
			selectedCount++
			selMap[i] = true
		}
		if i < len(a.importAlreadySaved) && a.importAlreadySaved[i] {
			alreadyCount++
		}
		songs[i] = library.Song{
			Title:    tr.Title,
			Artist:   tr.Artist,
			Album:    tr.Album,
			Duration: tr.Duration,
		}
	}

	summary := fmt.Sprintf("%d tracks found %s %d selected", len(res.Tracks), t.Glyphs.Dot, selectedCount)
	if alreadyCount > 0 {
		summary += fmt.Sprintf(" %s %d already in library", t.Glyphs.Dot, alreadyCount)
	}
	b.WriteString(t.Muted.Render(summary) + "\n")

	reserved := 6
	if res.Warning != "" {
		b.WriteString(t.Warning.Render(t.Glyphs.Warn+" "+res.Warning) + "\n")
		reserved++
	}
	b.WriteString("\n")

	b.WriteString(a.renderSongTable(songTableOpts{
		songs:        songs,
		cursor:       a.importCursor,
		availWidth:   mainW,
		visibleRows:  maxInt(3, mainH-reserved),
		selectedMark: selMap,
		emptyTitle:   "No tracks extracted",
		emptyAction:  "Press [esc] to try another URL.",
	}))

	hints := []Hint{
		{"enter", "import"}, {"space", "toggle"}, {"a", "all/none"},
		{"e", "rename PL"}, {"t", "PL/lib"}, {"esc", "back"},
	}
	return b.String(), hints
}

func importSourceLabel(src online.ImportSource) string {
	switch src {
	case online.SourceSpotify:
		return "SPOTIFY"
	case online.SourceYTMusic:
		return "YT MUSIC"
	case online.SourceYouTube:
		return "YOUTUBE"
	case online.SourceFile:
		return "FILE IMPORT"
	default:
		return "ONLINE"
	}
}

func (a *App) viewSpotifyAuth() (string, []Hint) {
	t := a.theme
	mainW, _ := a.mainContentSize()
	var b strings.Builder

	b.WriteString(t.Title.Render("Spotify Account Connection") + "\n")
	b.WriteString(t.Subtitle.Render("Optional OAuth PKCE for private playlists, >100 tracks, or Liked Songs") + "\n\n")

	if a.spotifyAuthLoading {
		b.WriteString(RenderTitledPanel(t, "SPOTIFY LOGIN", "", "\n"+a.spinnerView()+" "+t.Warning.Render("Waiting for Spotify login in browser...")+"\n\n"+t.Muted.Render("Callback: http://127.0.0.1:8888/callback")+"\n", minInt(mainW, 68), 6, true))
		return b.String(), []Hint{{"esc", "cancel"}}
	}

	if online.HasSpotifyAuth() {
		b.WriteString(RenderTitledPanel(t, "SPOTIFY CONNECTED", "", "\n"+t.Success.Render(t.Glyphs.Check+" Spotify account connected")+"\n\n"+t.Muted.Render("You can import Spotify Liked Songs and private playlists directly.")+"\n", minInt(mainW, 68), 6, false))
		return b.String(), []Hint{{"enter", "import Liked Songs"}, {"d", "disconnect"}, {"esc", "back"}}
	}

	steps := strings.Join([]string{
		t.Muted.Render("1. Create an app at developer.spotify.com/dashboard"),
		t.Muted.Render("2. Add Redirect URI: http://127.0.0.1:8888/callback"),
		t.Muted.Render("3. Paste your Client ID below and press Enter"),
	}, "\n")
	b.WriteString(RenderTitledPanel(t, "SETUP STEPS", "PKCE", steps, minInt(mainW, 72), 5, false) + "\n\n")

	b.WriteString(t.KeyHint.Render("Spotify Client ID") + "\n")
	b.WriteString(t.InputFocused.Width(minInt(mainW, 72)).Render(a.spotifyClientIDInput.View()) + "\n\n")

	if a.spotifyAuthErr != "" {
		b.WriteString(a.renderWrapped(t.Error, t.Glyphs.Cross+" "+a.spotifyAuthErr) + "\n")
	}

	return b.String(), []Hint{{"enter", "login in browser"}, {"esc", "back"}}
}

func (a *App) viewYTCookies() (string, []Hint) {
	t := a.theme
	mainW, _ := a.mainContentSize()
	var b strings.Builder

	b.WriteString(t.Title.Render("YouTube / YT Music Cookies Setup") + "\n")
	b.WriteString(t.Subtitle.Render("Needed for Liked Music (list=LM) & private playlists when browsers lock cookies") + "\n\n")

	if p := online.DefaultCookiesFile(); p != "" {
		b.WriteString(t.Success.Render(t.Glyphs.Check+" Saved cookies: ") + t.Muted.Render(p) + "\n\n")
	} else {
		b.WriteString(t.Muted.Render("Target file: "+online.CookiesFilePath()) + "\n\n")
	}

	steps := strings.Join([]string{
		t.Muted.Render("1. Open music.youtube.com signed in -> F12 -> Network -> reload (F5)"),
		t.Muted.Render("2. Right-click any music.youtube.com request -> Copy -> Copy as cURL"),
		t.Muted.Render("3. Paste below and press Enter (or paste a cookies.txt file path)"),
	}, "\n")
	b.WriteString(RenderTitledPanel(t, "HOW TO GRAB COOKIES", "no extensions", steps, minInt(mainW, 74), 5, false) + "\n\n")

	b.WriteString(t.KeyHint.Render("Paste cURL / Cookie header / cookies.txt path") + "\n")
	b.WriteString(t.InputFocused.Width(minInt(mainW, 74)).Render(a.ytCookiesInput.View()) + "\n\n")

	if a.ytCookiesErr != "" {
		b.WriteString(a.renderWrapped(t.Error, t.Glyphs.Cross+" "+a.ytCookiesErr) + "\n")
	}

	return b.String(), []Hint{{"enter", "save & use"}, {"ctrl+d", "clear saved"}, {"esc", "back"}}
}

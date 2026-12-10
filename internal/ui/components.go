package ui

import (
	"fmt"
	"strings"
	"time"

	"github.com/GhanshyamJha05/music-Cli/internal/library"
	"github.com/charmbracelet/lipgloss"
)

type navEntry struct {
	key    string
	label  string
	screen Screen
}

var primaryNav = []navEntry{
	{"0", "Home", ScreenHome},
	{"1", "Library", ScreenLibrary},
	{"2", "Search", ScreenSearch},
	{"3", "Playlists", ScreenPlaylists},
	{"4", "Add Song", ScreenAddSong},
	{"5", "Online", ScreenOnlineSearch},
	{"6", "Genres", ScreenRecommended},
	{"7", "Import", ScreenImport},
	{"n", "Player", ScreenNowPlaying},
}

func (a *App) navActiveScreen() Screen {
	switch a.screen {
	case ScreenPlaylistDetail, ScreenCreatePlaylist, ScreenAddToPlaylist:
		return ScreenPlaylists
	case ScreenOnlineResults:
		return ScreenOnlineSearch
	case ScreenImportPreview, ScreenSpotifyAuth, ScreenYTCookies:
		return ScreenImport
	default:
		return a.screen
	}
}

func (a *App) screenBreadcrumb() string {
	switch a.screen {
	case ScreenHome:
		return "Home"
	case ScreenLibrary:
		return "Library"
	case ScreenSearch:
		return "Search"
	case ScreenPlaylists:
		return "Playlists"
	case ScreenPlaylistDetail:
		if pl, ok := a.lib.FindPlaylistByID(a.activePlaylistID); ok {
			return "Playlists " + a.theme.Glyphs.Arrow + " " + pl.Name
		}
		return "Playlist"
	case ScreenNowPlaying:
		return "Now Playing"
	case ScreenAddSong:
		return "Add Song"
	case ScreenCreatePlaylist:
		return "Playlists " + a.theme.Glyphs.Arrow + " New"
	case ScreenAddToPlaylist:
		return "Add to Playlist"
	case ScreenOnlineSearch:
		return "Online Browse"
	case ScreenOnlineResults:
		return "Online " + a.theme.Glyphs.Arrow + " Results"
	case ScreenRecommended:
		if a.recActiveGenre != nil {
			return "Genres " + a.theme.Glyphs.Arrow + " " + a.recActiveGenre.Name
		}
		return "Recommended"
	case ScreenImport:
		return "Import URL / Liked"
	case ScreenImportPreview:
		return "Import " + a.theme.Glyphs.Arrow + " Preview"
	case ScreenSpotifyAuth:
		return "Import " + a.theme.Glyphs.Arrow + " Spotify OAuth"
	case ScreenYTCookies:
		return "Import " + a.theme.Glyphs.Arrow + " YT Cookies"
	default:
		return "Studio"
	}
}

// RenderTitledPanel draws a single-level bordered panel with title & optional right metadata
// embedded directly into the top border line (btop / rmpc aesthetic).
func RenderTitledPanel(t Theme, title, rightMeta, body string, width, minHeight int, focused bool) string {
	if width < 12 {
		width = 12
	}
	b := t.Glyphs.BoxBorder
	borderStyle := t.Divider
	titleStyle := t.SectionTitle
	if focused {
		borderStyle = t.Accent
		titleStyle = t.Accent
	}

	innerW := width - 4 // "│ " + content + " │"
	if innerW < 4 {
		innerW = 4
	}

	// Build top border: ╭─ Title ────── rightMeta ─╮
	leftSeg := borderStyle.Render(b.TopLeft+b.Top) + " " + titleStyle.Render(TruncateWidth(title, maxInt(4, width-10), t.Glyphs.Ellipsis)) + " "
	rightSeg := ""
	if rightMeta != "" && width >= 30 {
		rm := TruncateWidth(rightMeta, maxInt(4, width/3), t.Glyphs.Ellipsis)
		rightSeg = " " + t.Muted.Render(rm) + " " + borderStyle.Render(b.Top+b.TopRight)
	} else {
		rightSeg = borderStyle.Render(b.TopRight)
	}
	fillCount := width - DisplayWidth(leftSeg) - DisplayWidth(rightSeg)
	if fillCount < 0 {
		fillCount = 0
	}
	topLine := leftSeg + borderStyle.Render(strings.Repeat(b.Top, fillCount)) + rightSeg

	// Normalize body lines to innerW
	rawLines := strings.Split(strings.TrimRight(body, "\n"), "\n")
	if len(rawLines) == 1 && rawLines[0] == "" {
		rawLines = nil
	}
	contentTargetRows := len(rawLines)
	if minHeight-2 > contentTargetRows {
		contentTargetRows = minHeight - 2
	}

	var rows []string
	rows = append(rows, topLine)
	leftEdge := borderStyle.Render(b.Left) + " "
	rightEdge := " " + borderStyle.Render(b.Right)

	for i := 0; i < contentTargetRows; i++ {
		line := ""
		if i < len(rawLines) {
			line = TruncateWidth(rawLines[i], innerW, t.Glyphs.Ellipsis)
		}
		rows = append(rows, leftEdge+PadRightWidth(line, innerW)+rightEdge)
	}

	bottomLine := borderStyle.Render(b.BottomLeft + strings.Repeat(b.Bottom, width-2) + b.BottomRight)
	rows = append(rows, bottomLine)
	return strings.Join(rows, "\n")
}

// renderShell composes the responsive application frame:
// - Below minimum size -> polite resize message
// - Wide/Standard (>= 86 cols) -> Top Studio Header + Left Nav Rail + Main Workspace + Player Dock + Footer
// - Narrow (50-85 cols) -> Top Studio Header + Top Nav Strip + Main Workspace + Player Dock + Footer
func (a *App) renderShell(mainContent string, hints []Hint) string {
	t := a.theme
	if a.isTooSmall() {
		msg := strings.Join([]string{
			t.Title.Render("Terminal too small"),
			"",
			t.Muted.Render(fmt.Sprintf("Need at least %dx%d (current: %dx%d)", minTermWidth, minTermHeight, a.width, a.height)),
			t.KeyHint.Render("Resize window") + " " + t.KeyDesc.Render("or press") + " " + t.KeyHint.Render("q") + " " + t.KeyDesc.Render("to quit"),
		}, "\n")
		return lipgloss.Place(a.width, a.height, lipgloss.Center, lipgloss.Center, msg)
	}

	w, h := a.effectiveSize()

	header := a.renderStudioHeader(w)
	headerH := lipgloss.Height(header)

	showDock := a.screen != ScreenNowPlaying && (a.nowPlayingSong != nil || a.isLoading())
	dock := ""
	dockH := 0
	if showDock {
		dock = a.renderPlayerDock(w)
		dockH = lipgloss.Height(dock)
	}

	footer := a.renderFooter(hints, w)
	footerH := lipgloss.Height(footer)

	bodyH := h - headerH - dockH - footerH
	if bodyH < 5 {
		bodyH = 5
	}

	var middle string
	if a.isWideLayout() {
		rail := a.renderNavRail(sidebarWidth, bodyH)
		mainW := w - sidebarWidth - 1
		if mainW < 30 {
			mainW = 30
		}
		mainBox := lipgloss.NewStyle().
			Width(mainW).
			Height(bodyH).
			Padding(0, 1).
			Render(mainContent)
		middle = lipgloss.JoinHorizontal(lipgloss.Top, rail, mainBox)
	} else {
		topNav := a.renderTopNavBar(w)
		topNavH := lipgloss.Height(topNav)
		mainH := bodyH - topNavH
		if mainH < 4 {
			mainH = 4
		}
		mainBox := lipgloss.NewStyle().
			Width(w).
			Height(mainH).
			Padding(0, 1).
			Render(mainContent)
		middle = lipgloss.JoinVertical(lipgloss.Left, topNav, mainBox)
	}

	parts := []string{header, middle}
	if dock != "" {
		parts = append(parts, dock)
	}
	parts = append(parts, footer)
	return lipgloss.JoinVertical(lipgloss.Left, parts...)
}

func (a *App) renderStudioHeader(w int) string {
	t := a.theme
	left := t.BadgeAccent.Render(t.Glyphs.Note+" MUSIC-CLI") + " " + t.Muted.Render(a.screenBreadcrumb())

	var pills []string
	if a.shuffleMode {
		pills = append(pills, t.AccentSoft.Render(t.Glyphs.ShuffleOn))
	}
	switch a.loopMode {
	case LoopAll:
		pills = append(pills, t.Success.Render(t.Glyphs.LoopAll))
	case LoopOne:
		pills = append(pills, t.Warning.Render(t.Glyphs.LoopOne))
	}
	if w >= 72 && !t.NoColor {
		pills = append(pills, t.Muted.Render(t.Name))
	}
	if w >= 88 {
		pills = append(pills, t.KeyHint.Render(":")+t.KeyDesc.Render(" cmd"))
	}

	right := strings.Join(pills, "  ")
	innerW := maxInt(20, w-2)
	gap := innerW - DisplayWidth(left) - DisplayWidth(right)
	if gap < 1 {
		left = TruncateWidth(left, maxInt(12, innerW-DisplayWidth(right)-1), t.Glyphs.Ellipsis)
		gap = maxInt(1, innerW-DisplayWidth(left)-DisplayWidth(right))
	}
	barLine := left + strings.Repeat(" ", gap) + right
	return t.HeaderBar.Width(w).Render(barLine)
}

// mainContentSize returns the usable inner width and height of the main content area.
func (a *App) mainContentSize() (int, int) {
	w, h := a.effectiveSize()
	headerH := 2 // header text + bottom hairline
	showDock := a.screen != ScreenNowPlaying && (a.nowPlayingSong != nil || a.isLoading())
	dockH := 0
	if showDock {
		dockH = 3
	}
	footerH := 1
	if a.statusMsg != "" {
		footerH = 2
	}

	bodyH := h - headerH - dockH - footerH
	if a.isWideLayout() {
		mainW := w - sidebarWidth - 3
		if mainW < 30 {
			mainW = 30
		}
		if bodyH < 6 {
			bodyH = 6
		}
		return mainW, bodyH
	}
	mainW := w - 2
	if mainW < 30 {
		mainW = 30
	}
	mainH := bodyH - 2
	if mainH < 4 {
		mainH = 4
	}
	return mainW, mainH
}

func (a *App) renderNavRail(railW, height int) string {
	t := a.theme
	active := a.navActiveScreen()
	innerW := railW - 3

	var lines []string
	lines = append(lines, t.SectionTitle.Render(" BROWSE"))
	for _, item := range primaryNav[:4] {
		lines = append(lines, a.renderNavItem(item, active, innerW))
	}

	lines = append(lines, "")
	lines = append(lines, t.SectionTitle.Render(" DISCOVER"))
	for _, item := range primaryNav[4:8] {
		lines = append(lines, a.renderNavItem(item, active, innerW))
	}

	lines = append(lines, "")
	lines = append(lines, t.SectionTitle.Render(" STUDIO"))
	lines = append(lines, a.renderNavItem(primaryNav[8], active, innerW))

	if height >= 20 {
		lines = append(lines, "")
		lines = append(lines, t.Divider.Render(strings.Repeat(t.Glyphs.BoxBorder.Top, innerW)))
		lines = append(lines, t.Muted.Render(fmt.Sprintf(" %d tracks", len(a.lib.Songs))))
		lines = append(lines, t.Muted.Render(fmt.Sprintf(" %d playlists", len(a.lib.Playlists))))
		if a.nowPlayingSong != nil && a.pl.IsPlaying() && height >= 23 {
			lines = append(lines, " "+t.VisualizerBars(maxInt(8, innerW-2), a.vizFrame, true, a.pl.AudioMetrics()))
		}
	}

	content := strings.Join(lines, "\n")
	return lipgloss.NewStyle().
		Width(railW).
		Height(height).
		Border(t.Glyphs.BoxBorder, false, true, false, false).
		BorderForeground(t.BorderColor).
		Padding(0, 1).
		Render(content)
}

func (a *App) renderNavItem(item navEntry, active Screen, maxW int) string {
	t := a.theme
	isActive := item.screen == active
	prefix := "  "
	if isActive {
		prefix = t.Glyphs.Arrow + " "
	}
	label := fmt.Sprintf("%s[%s] %s", prefix, item.key, item.label)
	if item.screen == ScreenNowPlaying && a.nowPlayingSong != nil {
		if a.pl.IsPlaying() {
			label = fmt.Sprintf("%s[%s] %s %s", prefix, item.key, item.label, t.Glyphs.Play)
		} else if a.pl.IsPaused() {
			label = fmt.Sprintf("%s[%s] %s %s", prefix, item.key, item.label, t.Glyphs.Pause)
		}
	}
	label = PadRightWidth(TruncateWidth(label, maxW, t.Glyphs.Ellipsis), maxW)
	if isActive {
		return t.NavActive.Render(label)
	}
	return t.NavInactive.Render(label)
}

func (a *App) renderTopNavBar(w int) string {
	t := a.theme
	active := a.navActiveScreen()

	var tabs []string
	for _, item := range primaryNav {
		tag := fmt.Sprintf("[%s]%s", item.key, item.label)
		if item.screen == active {
			tabs = append(tabs, t.NavActive.Render(" "+tag+" "))
		} else {
			tabs = append(tabs, t.NavInactive.Render(" "+tag))
		}
	}
	row := TruncateWidth(strings.Join(tabs, " "), w-2, t.Glyphs.Ellipsis)
	divider := t.Divider.Render(strings.Repeat(t.Glyphs.BoxBorder.Top, w))
	return lipgloss.JoinVertical(lipgloss.Left, " "+row, divider)
}

func (a *App) renderPlayerDock(w int) string {
	t := a.theme
	innerW := maxInt(20, w-2)

	if a.nowPlayingSong == nil {
		elapsed := ""
		if !a.loadingSince.IsZero() {
			secs := int(time.Since(a.loadingSince).Seconds())
			if secs >= 1 {
				elapsed = fmt.Sprintf(" (%ds)", secs)
			}
		}
		line := a.spinnerView() + " " + t.Warning.Render("Buffering online track"+elapsed+"...") + "  " + t.Muted.Render("esc cancel")
		return t.Dock.Width(w).Render(TruncateWidth(line, innerW, t.Glyphs.Ellipsis))
	}

	s := a.nowPlayingSong
	playing := a.pl.IsPlaying()
	badge := t.BadgePlay.Render(t.Glyphs.Play + " PLAY")
	if a.pl.IsPaused() {
		badge = t.BadgePause.Render(t.Glyphs.Pause + " PAUSE")
	} else if !playing {
		badge = t.BadgeMuted.Render(t.Glyphs.Stop + " STOP")
	}

	elapsed := a.pl.Elapsed()
	var pct float64
	if s.Duration > 0 {
		pct = elapsed.Seconds() / float64(s.Duration)
		if pct > 1 {
			pct = 1
		}
	}
	elapsedStr := fmt.Sprintf("%d:%02d", int(elapsed.Minutes()), int(elapsed.Seconds())%60)
	totalStr := library.FormatDuration(s.Duration)

	vol := int(a.pl.GetVolume() * 100)
	var extra []string
	if a.shuffleMode {
		extra = append(extra, t.AccentSoft.Render(t.Glyphs.ShuffleOn))
	}
	switch a.loopMode {
	case LoopAll:
		extra = append(extra, t.Success.Render(t.Glyphs.LoopAll))
	case LoopOne:
		extra = append(extra, t.Warning.Render(t.Glyphs.LoopOne))
	}
	if len(a.queueSongs) > 1 {
		extra = append(extra, t.Muted.Render(fmt.Sprintf("%d/%d", a.queueIndex+1, len(a.queueSongs))))
	}
	extraStr := ""
	if len(extra) > 0 {
		extraStr = " " + strings.Join(extra, " ")
	}

	eq := ""
	if innerW >= 78 {
		eq = " " + t.VisualizerBars(12, a.vizFrame, playing, a.pl.AudioMetrics())
	}

	rightMeta := fmt.Sprintf("%s/%s  Vol %d%%%s", elapsedStr, totalStr, vol, extraStr)
	rightW := DisplayWidth(rightMeta)

	titleMax := maxInt(12, innerW-DisplayWidth(badge)-rightW-DisplayWidth(eq)-8)
	trackText := s.Title
	if s.Artist != "" {
		trackText += " — " + s.Artist
	}
	trackText = TruncateWidth(trackText, titleMax, t.Glyphs.Ellipsis)

	topLeft := badge + eq + "  " + t.Title.Render(trackText)
	gap := maxInt(1, innerW-DisplayWidth(topLeft)-rightW)
	line1 := topLeft + strings.Repeat(" ", gap) + t.Muted.Render(rightMeta)

	barW := clampInt(innerW-2, 10, 76)
	line2 := " " + t.ProgressBar(pct, barW)

	return t.Dock.Width(w).Render(line1 + "\n" + line2)
}

func (a *App) renderFooter(hints []Hint, w int) string {
	t := a.theme
	var lines []string

	if a.statusMsg != "" {
		var statusLine string
		if a.statusIsError {
			statusLine = t.Error.Render(" " + t.Glyphs.Cross + " " + a.statusMsg)
		} else {
			statusLine = t.Success.Render(" " + t.Glyphs.Check + " " + a.statusMsg)
		}
		lines = append(lines, TruncateWidth(statusLine, w-1, t.Glyphs.Ellipsis))
	}

	hintBar := " " + RenderHintBar(t, hints, w-2)
	lines = append(lines, hintBar)
	return strings.Join(lines, "\n")
}

func (a *App) spinnerView() string {
	if a.theme.ReducedMotion {
		return a.theme.Accent.Render(a.theme.Glyphs.Dot)
	}
	return a.spinner.View()
}

// ── Virtualized, Display-Width-Safe Song Table ────────────────────────────────

type songTableOpts struct {
	songs        []library.Song
	cursor       int
	nowPlaying   *library.Song
	availWidth   int
	visibleRows  int
	sortMode     SortMode
	showSort     bool
	emptyTitle   string
	emptyAction  string
	selectedMark map[int]bool // optional checkbox map (for ImportPreview)
}

func (a *App) renderSongTable(opts songTableOpts) string {
	t := a.theme
	w := maxInt(30, opts.availWidth)

	if len(opts.songs) == 0 {
		return "\n" + RenderTitledPanel(t, opts.emptyTitle, "", "\n"+t.Muted.Render(opts.emptyAction)+"\n", minInt(w, 64), 6, false)
	}

	showAlbum := w >= 72
	showCheck := opts.selectedMark != nil

	markW := 2
	checkW := 0
	if showCheck {
		checkW = 4
	}
	numW := 4
	durW := 6
	gutters := 6
	if showAlbum {
		gutters += 2
	}

	remain := maxInt(18, w-(markW+checkW+numW+durW+gutters))

	var titleW, artistW, albumW int
	if showAlbum {
		titleW = int(float64(remain) * 0.44)
		artistW = int(float64(remain) * 0.30)
		albumW = remain - titleW - artistW
	} else {
		titleW = int(float64(remain) * 0.60)
		artistW = remain - titleW
	}
	titleW = maxInt(10, titleW)
	artistW = maxInt(8, artistW)

	titleHdr := "TITLE"
	artistHdr := "ARTIST"
	durHdr := "TIME"
	if opts.showSort {
		switch opts.sortMode {
		case SortTitle:
			titleHdr += " " + t.Glyphs.SortAsc
		case SortArtist:
			artistHdr += " " + t.Glyphs.SortAsc
		case SortDuration:
			durHdr = t.Glyphs.SortDesc + " TIME"
		}
	}

	var hdrParts []string
	hdrParts = append(hdrParts, strings.Repeat(" ", markW))
	if showCheck {
		hdrParts = append(hdrParts, PadRightWidth("", checkW))
	}
	hdrParts = append(hdrParts, PadRightWidth("#", numW))
	hdrParts = append(hdrParts, PadRightWidth(titleHdr, titleW))
	hdrParts = append(hdrParts, PadRightWidth(artistHdr, artistW))
	if showAlbum {
		hdrParts = append(hdrParts, PadRightWidth("ALBUM", albumW))
	}
	hdrParts = append(hdrParts, PadLeftWidth(durHdr, durW))

	headerLine := strings.Join(hdrParts, " ")
	divW := minInt(w, DisplayWidth(headerLine)+2)

	var b strings.Builder
	b.WriteString(t.TableHeader.Render(headerLine) + "\n")
	b.WriteString(t.Divider.Render(strings.Repeat(t.Glyphs.BoxBorder.Top, divW)) + "\n")

	vis := maxInt(1, opts.visibleRows)
	start := maxInt(0, opts.cursor-vis/2)
	end := minInt(len(opts.songs), start+vis)
	if end-start < vis && start > 0 {
		start = maxInt(0, end-vis)
	}

	for i := start; i < end; i++ {
		s := opts.songs[i]
		isSelected := i == opts.cursor
		isPlaying := opts.nowPlaying != nil &&
			((opts.nowPlaying.ID != "" && opts.nowPlaying.ID == s.ID) ||
				(opts.nowPlaying.Title == s.Title && opts.nowPlaying.Artist == s.Artist))

		mark := "  "
		if isPlaying {
			mark = t.Glyphs.Note + " "
		} else if isSelected {
			mark = t.Glyphs.Arrow + " "
		}

		num := fmt.Sprintf("%2d.", i+1)
		title := PadRightWidth(TruncateWidth(s.Title, titleW, t.Glyphs.Ellipsis), titleW)
		artist := PadRightWidth(TruncateWidth(s.Artist, artistW, t.Glyphs.Ellipsis), artistW)
		dur := PadLeftWidth(library.FormatDuration(s.Duration), durW)

		var rowParts []string
		rowParts = append(rowParts, mark)
		if showCheck {
			chk := "[ ]"
			if opts.selectedMark[i] {
				chk = "[" + t.Glyphs.Check + "]"
			}
			rowParts = append(rowParts, PadRightWidth(chk, checkW))
		}
		rowParts = append(rowParts, PadRightWidth(num, numW))
		rowParts = append(rowParts, title)
		rowParts = append(rowParts, artist)
		if showAlbum {
			album := PadRightWidth(TruncateWidth(s.Album, albumW, t.Glyphs.Ellipsis), albumW)
			rowParts = append(rowParts, album)
		}
		rowParts = append(rowParts, dur)

		line := PadRightWidth(strings.Join(rowParts, " "), divW)
		if isSelected {
			b.WriteString(t.Selected.Render(line) + "\n")
		} else if isPlaying {
			b.WriteString(t.PlayingRow.Render(line) + "\n")
		} else if showCheck && !opts.selectedMark[i] {
			b.WriteString(t.Muted.Render(line) + "\n")
		} else {
			b.WriteString(t.Body.Render(line) + "\n")
		}
	}

	if len(opts.songs) > vis {
		pos := fmt.Sprintf("%d/%d", opts.cursor+1, len(opts.songs))
		b.WriteString(t.Muted.Render(PadLeftWidth(pos, divW)) + "\n")
	}

	return b.String()
}

// ── Modals (Help, Theme Picker, Command Palette, Confirm) ─────────────────────

func (a *App) renderWithModalOverlay(base string, modal string) string {
	w, h := a.effectiveSize()
	_ = base
	return lipgloss.Place(w, h, lipgloss.Center, lipgloss.Center, modal)
}

func (a *App) renderThemePicker() string {
	t := a.theme
	w, _ := a.effectiveSize()
	modalW := minInt(64, maxInt(44, w-8))
	innerW := modalW - 4

	var b strings.Builder
	b.WriteString(t.Subtitle.Render("Arrow through palettes to preview live across the studio") + "\n\n")

	for i, td := range allThemes {
		preset := ThemePreset(i)
		swatches := ThemeSwatches(preset, t.NoColor, t.Glyphs.ASCII)
		mark := "  "
		if i == a.themeCursor {
			mark = t.Glyphs.Arrow + " "
		}
		name := PadRightWidth(td.Name, 18)
		tag := TruncateWidth(td.Tagline, maxInt(10, innerW-32), t.Glyphs.Ellipsis)
		if i == a.themeCursor {
			row := mark + name + " " + swatches + "  " + tag
			b.WriteString(t.Selected.Render(PadRightWidth(row, innerW)) + "\n")
		} else {
			b.WriteString(mark + t.Title.Render(name) + " " + swatches + "  " + t.Muted.Render(tag) + "\n")
		}
	}

	b.WriteString("\n" + t.Muted.Render("↑/↓ preview · Enter save · Esc revert"))
	return RenderTitledPanel(t, "THEME STUDIO", fmt.Sprintf("%d/%d", a.themeCursor+1, len(allThemes)), b.String(), modalW, 12, true)
}

type paletteCmd struct {
	id      string
	label   string
	keyHint string
}

var allPaletteCommands = []paletteCmd{
	{"nav:home", "Go to Home Studio", "0"},
	{"nav:library", "Go to Library", "1"},
	{"nav:search", "Go to Local Search", "2"},
	{"nav:playlists", "Go to Playlists", "3"},
	{"nav:add", "Add Local Song", "4"},
	{"nav:online", "Online Browse (YouTube)", "5"},
	{"nav:genres", "Recommended Genres", "6"},
	{"nav:import", "Import URL / Liked Music", "7"},
	{"nav:player", "Open Now Playing Studio", "n"},
	{"play:pause", "Playback: Pause / Resume", "space"},
	{"play:next", "Playback: Next Track", "tab / >"},
	{"play:prev", "Playback: Previous Track", "s-tab / <"},
	{"play:stop", "Playback: Stop & Clear Queue", "s"},
	{"play:shuffle", "Toggle Shuffle Mode", "z"},
	{"play:loop", "Cycle Loop Mode (Off / All / One)", "r"},
	{"ui:viz", "Cycle Visualizer (Spectrum / Waveform / Minimal)", "v"},
	{"ui:deck", "Cycle Deck View (Cover / Cassette / Vinyl)", "c"},
	{"ui:theme", "Open Theme Studio (7 palettes)", "T"},
	{"ui:help", "Show Keyboard Shortcuts", "?"},
}

func (a *App) filteredPaletteCommands() []paletteCmd {
	q := strings.ToLower(strings.TrimSpace(a.paletteInput.Value()))
	if q == "" {
		return allPaletteCommands
	}
	var out []paletteCmd
	for _, c := range allPaletteCommands {
		if strings.Contains(strings.ToLower(c.label), q) || strings.Contains(strings.ToLower(c.id), q) {
			out = append(out, c)
		}
	}
	return out
}

func (a *App) renderCommandPalette() string {
	t := a.theme
	w, _ := a.effectiveSize()
	modalW := minInt(66, maxInt(44, w-8))
	innerW := modalW - 4

	var b strings.Builder
	b.WriteString(t.InputFocused.Width(innerW).Render(a.paletteInput.View()) + "\n\n")

	cmds := a.filteredPaletteCommands()
	if len(cmds) == 0 {
		b.WriteString(t.Muted.Render("No matching commands.") + "\n")
	} else {
		vis := 8
		start := maxInt(0, a.paletteCursor-vis/2)
		end := minInt(len(cmds), start+vis)
		if end-start < vis && start > 0 {
			start = maxInt(0, end-vis)
		}
		for i := start; i < end; i++ {
			c := cmds[i]
			mark := "  "
			if i == a.paletteCursor {
				mark = t.Glyphs.Arrow + " "
			}
			hint := PadLeftWidth(c.keyHint, 10)
			lbl := PadRightWidth(TruncateWidth(c.label, maxInt(14, innerW-14), t.Glyphs.Ellipsis), maxInt(14, innerW-14))
			if i == a.paletteCursor {
				b.WriteString(t.Selected.Render(mark+lbl+hint) + "\n")
			} else {
				b.WriteString(mark + t.Body.Render(lbl) + t.KeyHint.Render(hint) + "\n")
			}
		}
	}
	b.WriteString("\n" + t.Muted.Render("↑/↓ select · Enter run · Esc close"))
	return RenderTitledPanel(t, "COMMAND PALETTE", fmt.Sprintf("%d cmds", len(cmds)), b.String(), modalW, 12, true)
}

func (a *App) renderHelpModal() string {
	t := a.theme
	w, _ := a.effectiveSize()
	modalW := minInt(74, maxInt(44, w-8))

	sections := []struct {
		title string
		items []Hint
	}{
		{
			"Navigation & Studio",
			[]Hint{
				{"0", "Home studio"},
				{"1..7", "Jump to section (Library..Import)"},
				{": / ctrl+p", "Command palette"},
				{"T", "Theme Studio (7 palettes)"},
				{"↑/k ↓/j", "Move cursor / scroll"},
				{"g / G", "Jump to top / bottom"},
				{"esc / h", "Back one level"},
				{"?", "Toggle this help"},
				{"q / ctrl+c", "Quit"},
			},
		},
		{
			"Playback, Queue & Visualizer",
			[]Hint{
				{"enter", "Play selected track"},
				{"space / p", "Pause / Resume"},
				{"s", "Stop playback & clear queue"},
				{"tab / >", "Next track"},
				{"s-tab / <", "Previous track"},
				{"z", "Toggle shuffle"},
				{"r", "Cycle loop (Off / All / One)"},
				{"v", "Cycle visualizer (Spectrum / Wave / Min)"},
				{"c", "Cycle deck (Cover / Cassette / Vinyl)"},
				{"←/→ or [/]", "Seek ±5s / ±15s"},
				{"+ / -", "Volume up / down"},
			},
		},
		{
			"Library & Playlists",
			[]Hint{
				{"/", "Live filter library"},
				{"o", "Cycle sort (Order/Title/Artist/Time)"},
				{"K / J", "Reorder track up / down"},
				{"a", "Add to playlist / save online track"},
				{"d", "Remove (with confirmation)"},
			},
		},
	}

	var b strings.Builder
	for idx, sec := range sections {
		b.WriteString(t.Accent.Render(sec.title) + "\n")
		for _, item := range sec.items {
			k := PadRightWidth(t.KeyHint.Render(item.Key), 15)
			b.WriteString("  " + k + " " + t.Body.Render(item.Desc) + "\n")
		}
		if idx < len(sections)-1 {
			b.WriteString("\n")
		}
	}

	b.WriteString("\n" + t.Muted.Render("Press Esc or ? to close"))
	return RenderTitledPanel(t, "KEYBOARD SHORTCUTS", t.Name, b.String(), modalW, 18, true)
}

func (a *App) renderConfirmModal() string {
	t := a.theme
	w, _ := a.effectiveSize()
	modalW := minInt(56, maxInt(38, w-10))

	cancelBtn := t.Selected.Render(" [N]o, Cancel ")
	confirmBtn := t.Muted.Render(" [y]es, Confirm ")
	if a.confirmYes {
		cancelBtn = t.Muted.Render(" [n]o, Cancel ")
		confirmBtn = t.Error.Reverse(true).Render(" [Y]es, Confirm ")
	}

	body := strings.Join([]string{
		t.Warning.Render(t.Glyphs.Warn + " " + a.confirmTitle),
		"",
		t.Body.Width(modalW - 6).Render(a.confirmMessage),
		"",
		cancelBtn + "   " + confirmBtn,
		"",
		t.Muted.Render("←/→ or Tab choose · Enter confirm · Esc cancel"),
	}, "\n")

	return RenderTitledPanel(t, "CONFIRM ACTION", "", body, modalW, 8, true)
}

func minInt(a, b int) int {
	if a < b {
		return a
	}
	return b
}

func maxInt(a, b int) int {
	if a > b {
		return a
	}
	return b
}

func clampInt(v, lo, hi int) int {
	if v < lo {
		return lo
	}
	if v > hi {
		return hi
	}
	return v
}

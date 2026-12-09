package online

import (
	"bytes"
	"context"
	"crypto/sha1"
	"encoding/csv"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"regexp"
	"strconv"
	"strings"
	"time"
)

// ImportSource identifies the platform or file format an import came from.
type ImportSource string

const (
	SourceYouTube ImportSource = "youtube"
	SourceYTMusic ImportSource = "ytmusic"
	SourceSpotify ImportSource = "spotify"
	SourceFile    ImportSource = "file"
	SourceOther   ImportSource = "other"
)

// ImportOptions configures optional authentication for private playlists or liked music.
type ImportOptions struct {
	CookieBrowser string // e.g. "chrome", "edge", "firefox", "brave", "opera", "vivaldi"
	CookiesFile   string // path to Netscape cookies.txt
	SpotifyToken  string // optional Spotify OAuth access token override
}

// ImportPlaylistResult holds tracks and metadata extracted from a URL or file.
type ImportPlaylistResult struct {
	PlaylistName string
	Source       ImportSource
	SourceURL    string
	Tracks       []OnlineTrack
	Warning      string
}

// DefaultCookiesFile returns the default cookies.txt path inside ~/.music-Cli if it exists.
func DefaultCookiesFile() string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return ""
	}
	p := filepath.Join(home, ".music-Cli", "cookies.txt")
	if fi, err := os.Stat(p); err == nil && !fi.IsDir() {
		return p
	}
	return ""
}

// normalizeImportInput trims whitespace, surrounding quotes, and adds https:// for bare domain URLs.
func normalizeImportInput(raw string) string {
	s := strings.TrimSpace(raw)
	if len(s) >= 2 {
		if (s[0] == '"' && s[len(s)-1] == '"') || (s[0] == '\'' && s[len(s)-1] == '\'') {
			s = strings.TrimSpace(s[1 : len(s)-1])
		}
	}
	lower := strings.ToLower(s)
	bareDomains := []string{
		"open.spotify.com/",
		"spotify.link/",
		"music.youtube.com/",
		"www.youtube.com/",
		"youtube.com/",
		"m.youtube.com/",
		"youtu.be/",
	}
	for _, d := range bareDomains {
		if strings.HasPrefix(lower, d) {
			return "https://" + s
		}
	}
	return s
}

// LooksLikeImportURL returns true if the input looks like a URL, Spotify URI, or local CSV/JSON file
// rather than a plain text search query.
func LooksLikeImportURL(raw string) bool {
	s := normalizeImportInput(raw)
	if s == "" {
		return false
	}
	lower := strings.ToLower(s)
	if strings.HasPrefix(lower, "http://") ||
		strings.HasPrefix(lower, "https://") ||
		strings.HasPrefix(lower, "spotify:") {
		return true
	}
	if strings.HasSuffix(lower, ".csv") || strings.HasSuffix(lower, ".json") {
		if fi, err := os.Stat(s); err == nil && !fi.IsDir() {
			return true
		}
	}
	return false
}

// DetectImportTarget classifies the input as YouTube, YouTube Music, Spotify, local file, or other URL.
func DetectImportTarget(raw string) ImportSource {
	s := normalizeImportInput(raw)
	lower := strings.ToLower(s)

	if strings.HasPrefix(lower, "spotify:") {
		return SourceSpotify
	}
	if strings.HasPrefix(lower, "http://") || strings.HasPrefix(lower, "https://") {
		u, err := url.Parse(s)
		if err == nil {
			host := strings.ToLower(u.Hostname())
			switch {
			case host == "open.spotify.com" || strings.HasSuffix(host, ".spotify.com") || host == "spotify.link":
				return SourceSpotify
			case host == "music.youtube.com":
				return SourceYTMusic
			case host == "youtube.com" || strings.HasSuffix(host, ".youtube.com") || host == "youtu.be":
				return SourceYouTube
			default:
				return SourceOther
			}
		}
		return SourceOther
	}
	if strings.HasSuffix(lower, ".csv") || strings.HasSuffix(lower, ".json") {
		return SourceFile
	}
	if fi, err := os.Stat(s); err == nil && !fi.IsDir() {
		return SourceFile
	}
	return SourceOther
}

// BuildYtSearchQuery builds a yt-dlp ytsearch1 query for a track given its title and artist.
func BuildYtSearchQuery(title, artist string) string {
	t := strings.TrimSpace(title)
	a := strings.TrimSpace(artist)
	if a != "" && t != "" {
		return "ytsearch1:" + a + " - " + t
	}
	if t != "" {
		return "ytsearch1:" + t
	}
	return "ytsearch1:" + a
}

func slugID(s string) string {
	sum := sha1.Sum([]byte(strings.ToLower(strings.TrimSpace(s))))
	return hex.EncodeToString(sum[:8])
}

func cleanSpaces(s string) string {
	return strings.TrimSpace(strings.ReplaceAll(s, "\u00a0", " "))
}

func cleanYTArtist(artist string) string {
	a := cleanSpaces(artist)
	a = strings.TrimSuffix(a, " - Topic")
	return strings.TrimSpace(a)
}

// ImportFromInput fetches tracks from a YouTube/YT Music URL, Spotify URL/URI, or local CSV/JSON file.
func ImportFromInput(rawInput string, opts ImportOptions) (*ImportPlaylistResult, error) {
	s := normalizeImportInput(rawInput)
	if s == "" {
		return nil, errors.New("please enter a playlist URL, track URL, or file path")
	}

	switch DetectImportTarget(s) {
	case SourceFile:
		return ParseImportFile(s)
	case SourceSpotify:
		return FetchSpotifyURL(s, opts)
	case SourceYouTube, SourceYTMusic, SourceOther:
		if !strings.HasPrefix(strings.ToLower(s), "http://") && !strings.HasPrefix(strings.ToLower(s), "https://") {
			return nil, fmt.Errorf("unrecognized URL or file path: %s", s)
		}
		return FetchYtdlpPlaylist(s, opts)
	default:
		return nil, fmt.Errorf("unsupported input: %s", s)
	}
}

// ── YouTube / YouTube Music / yt-dlp Playlist Importer ───────────────────────

// FetchYtdlpPlaylist extracts playlist or single-track metadata via yt-dlp without downloading audio.
func FetchYtdlpPlaylist(rawURL string, opts ImportOptions) (*ImportPlaylistResult, error) {
	if !YtdlpAvailable() {
		return nil, errors.New("yt-dlp not found — install yt-dlp to import YouTube / YouTube Music URLs")
	}

	source := DetectImportTarget(rawURL)
	if source != SourceYTMusic && source != SourceYouTube {
		source = SourceOther
	}

	args := []string{
		"--dump-single-json",
		"--flat-playlist",
		"--yes-playlist",
		"--playlist-end", "500",
		"--ignore-errors",
		"--quiet",
		"--no-warnings",
	}
	if opts.CookiesFile != "" {
		args = append(args, "--cookies", opts.CookiesFile)
	} else if opts.CookieBrowser != "" {
		args = append(args, "--cookies-from-browser", opts.CookieBrowser)
	}
	args = append(args, "--", rawURL)

	ctx, cancel := context.WithTimeout(context.Background(), 90*time.Second)
	defer cancel()

	cmd := exec.CommandContext(ctx, "yt-dlp", args...)
	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	if ctx.Err() != nil {
		return nil, errors.New("yt-dlp timed out while reading playlist (90s)")
	}

	outBytes := bytes.TrimSpace(stdout.Bytes())
	errText := strings.TrimSpace(stderr.String())

	// With --ignore-errors, yt-dlp may still return valid JSON even if some videos exited non-zero.
	if err != nil && len(outBytes) == 0 {
		return nil, formatYtdlpPlaylistErr(rawURL, opts, err, errText)
	}

	res, parseErr := parseYtdlpPlaylistJSON(outBytes, rawURL, source)
	if parseErr != nil {
		if errText != "" {
			return nil, formatYtdlpPlaylistErr(rawURL, opts, parseErr, errText)
		}
		return nil, parseErr
	}

	if len(res.Tracks) == 0 {
		if isLikedPlaylistURL(rawURL) && opts.CookieBrowser == "" && opts.CookiesFile == "" {
			return nil, errors.New("YouTube Liked Music is private — press [Tab] to select browser cookies (Chrome, Firefox, Edge, etc.) and try again")
		}
		if errText != "" {
			return nil, formatYtdlpPlaylistErr(rawURL, opts, errors.New("no tracks found"), errText)
		}
		return nil, errors.New("no playable tracks found at that URL (playlist may be empty or private)")
	}

	return res, nil
}

func isLikedPlaylistURL(rawURL string) bool {
	u, err := url.Parse(rawURL)
	if err != nil {
		return false
	}
	list := strings.ToUpper(u.Query().Get("list"))
	return list == "LM" || list == "LL"
}

func formatYtdlpPlaylistErr(rawURL string, opts ImportOptions, err error, stderr string) error {
	lowerErr := strings.ToLower(stderr)
	if isLikedPlaylistURL(rawURL) && opts.CookieBrowser == "" && opts.CookiesFile == "" {
		return errors.New("YouTube Liked Music requires login — press [Tab] to select browser cookies (Chrome, Firefox, Edge, etc.)")
	}
	if strings.Contains(lowerErr, "could not copy") && strings.Contains(lowerErr, "cookie") {
		return errors.New("could not read browser cookies (close the browser first, try Firefox/Edge, or export cookies.txt to ~/.music-Cli/cookies.txt)")
	}
	if strings.Contains(lowerErr, "dpapi") || strings.Contains(lowerErr, "app-bound") || strings.Contains(lowerErr, "decrypt") {
		return errors.New("browser encrypted cookies blocked — try Firefox or place exported cookies.txt in ~/.music-Cli/cookies.txt")
	}
	if strings.Contains(lowerErr, "private") || strings.Contains(lowerErr, "sign in") || strings.Contains(lowerErr, "login") {
		return errors.New("playlist is private or requires sign-in — press [Tab] to select browser cookies or use cookies.txt")
	}
	if stderr != "" {
		// Trim to first meaningful line
		lines := strings.Split(stderr, "\n")
		msg := strings.TrimSpace(lines[len(lines)-1])
		if len(msg) > 180 {
			msg = msg[:180] + "..."
		}
		return fmt.Errorf("yt-dlp error: %s", msg)
	}
	return fmt.Errorf("yt-dlp error: %w", err)
}

func parseYtdlpPlaylistJSON(data []byte, rawURL string, source ImportSource) (*ImportPlaylistResult, error) {
	var payload struct {
		ID         string  `json:"id"`
		Title      string  `json:"title"`
		Uploader   string  `json:"uploader"`
		Channel    string  `json:"channel"`
		Artist     string  `json:"artist"`
		Album      string  `json:"album"`
		Duration   float64 `json:"duration"`
		WebpageURL string  `json:"webpage_url"`
		URL        string  `json:"url"`
		Entries    []struct {
			ID         string  `json:"id"`
			Title      string  `json:"title"`
			Uploader   string  `json:"uploader"`
			Channel    string  `json:"channel"`
			Creator    string  `json:"creator"`
			Artist     string  `json:"artist"`
			Album      string  `json:"album"`
			Duration   float64 `json:"duration"`
			URL        string  `json:"url"`
			WebpageURL string  `json:"webpage_url"`
		} `json:"entries"`
	}

	if err := json.Unmarshal(data, &payload); err != nil {
		return nil, fmt.Errorf("could not parse yt-dlp output: %w", err)
	}

	trackSource := "ytdlp"
	if source == SourceYTMusic {
		trackSource = "ytmusic"
	}

	var tracks []OnlineTrack
	if len(payload.Entries) > 0 {
		for _, e := range payload.Entries {
			title := cleanSpaces(e.Title)
			if title == "" || title == "[Private video]" || title == "[Deleted video]" {
				continue
			}
			artist := firstNonEmpty(e.Artist, e.Creator, e.Channel, e.Uploader)
			artist = cleanYTArtist(artist)

			webURL := firstNonEmpty(e.WebpageURL, e.URL)
			if webURL == "" && e.ID != "" {
				if source == SourceYTMusic {
					webURL = "https://music.youtube.com/watch?v=" + e.ID
				} else {
					webURL = "https://www.youtube.com/watch?v=" + e.ID
				}
			} else if webURL != "" && !strings.HasPrefix(strings.ToLower(webURL), "http") && e.ID != "" {
				webURL = "https://www.youtube.com/watch?v=" + e.ID
			}
			if webURL == "" {
				continue
			}

			id := e.ID
			if id == "" {
				id = slugID(title + "_" + artist)
			}

			tracks = append(tracks, OnlineTrack{
				ID:        id,
				Title:     title,
				Artist:    artist,
				Album:     cleanSpaces(e.Album),
				Duration:  int(e.Duration),
				StreamURL: webURL,
				Source:    trackSource,
			})
		}
	} else if cleanSpaces(payload.Title) != "" {
		// Single video / track URL
		title := cleanSpaces(payload.Title)
		artist := cleanYTArtist(firstNonEmpty(payload.Artist, payload.Channel, payload.Uploader))
		webURL := firstNonEmpty(payload.WebpageURL, payload.URL, rawURL)
		id := payload.ID
		if id == "" {
			id = slugID(title + "_" + artist)
		}
		tracks = append(tracks, OnlineTrack{
			ID:        id,
			Title:     title,
			Artist:    artist,
			Album:     cleanSpaces(payload.Album),
			Duration:  int(payload.Duration),
			StreamURL: webURL,
			Source:    trackSource,
		})
	}

	plName := cleanSpaces(payload.Title)
	if plName == "" {
		if u, err := url.Parse(rawURL); err == nil {
			switch strings.ToUpper(u.Query().Get("list")) {
			case "LM":
				plName = "YouTube Music Liked"
			case "LL":
				plName = "YouTube Liked"
			}
		}
	}
	if plName == "" {
		if len(tracks) == 1 {
			plName = tracks[0].Title
		} else {
			plName = "YouTube Playlist"
		}
	}

	return &ImportPlaylistResult{
		PlaylistName: plName,
		Source:       source,
		SourceURL:    rawURL,
		Tracks:       tracks,
	}, nil
}

// ── Spotify URL Importer ─────────────────────────────────────────────────────

var nextDataScriptRe = regexp.MustCompile(`(?is)<script[^>]*\bid=["']__NEXT_DATA__["'][^>]*>(.*?)</script>`)

// parseSpotifyResource extracts kind ("playlist", "album", "track", "artist", "collection") and ID.
func parseSpotifyResource(rawURL string) (kind, id string, err error) {
	s := normalizeImportInput(rawURL)
	if strings.HasPrefix(strings.ToLower(s), "spotify:") {
		parts := strings.Split(s, ":")
		if len(parts) >= 3 {
			return strings.ToLower(parts[1]), parts[2], nil
		}
		return "", "", fmt.Errorf("invalid Spotify URI: %s", rawURL)
	}

	u, err := url.Parse(s)
	if err != nil {
		return "", "", fmt.Errorf("invalid Spotify URL: %w", err)
	}
	segs := strings.Split(strings.Trim(u.Path, "/"), "/")
	// Strip optional locale prefix like "intl-en"
	if len(segs) > 0 && strings.HasPrefix(strings.ToLower(segs[0]), "intl-") {
		segs = segs[1:]
	}
	// Strip optional "embed" prefix
	if len(segs) > 0 && strings.EqualFold(segs[0], "embed") {
		segs = segs[1:]
	}
	if len(segs) < 2 {
		return "", "", fmt.Errorf("could not find playlist/album/track ID in Spotify URL: %s", rawURL)
	}
	return strings.ToLower(segs[0]), segs[1], nil
}

var sharedHTTPClient = &http.Client{Timeout: 20 * time.Second}

func resolveSpotifyShortLink(rawURL string) (string, error) {
	req, err := http.NewRequest(http.MethodGet, rawURL, nil)
	if err != nil {
		return rawURL, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36")
	resp, err := sharedHTTPClient.Do(req)
	if err != nil {
		return rawURL, err
	}
	defer resp.Body.Close()
	if resp.Request != nil && resp.Request.URL != nil {
		return resp.Request.URL.String(), nil
	}
	return rawURL, nil
}

// FetchSpotifyURL fetches tracks from a Spotify playlist, album, track, artist, or liked songs URL.
func FetchSpotifyURL(rawURL string, opts ImportOptions) (*ImportPlaylistResult, error) {
	resolved := normalizeImportInput(rawURL)
	if u, err := url.Parse(resolved); err == nil && strings.EqualFold(u.Hostname(), "spotify.link") {
		if target, rErr := resolveSpotifyShortLink(resolved); rErr == nil {
			resolved = target
		}
	}

	kind, id, err := parseSpotifyResource(resolved)
	if err != nil {
		return nil, err
	}

	// Check if user has Spotify OAuth token available
	token := opts.SpotifyToken
	if token == "" && HasSpotifyAuth() {
		if t, tErr := GetValidSpotifyToken(); tErr == nil {
			token = t
		}
	}

	if kind == "collection" {
		if token != "" {
			return FetchSpotifyLikedSongsAPI(token)
		}
		return nil, errors.New("Spotify Liked Songs are private — either paste an Exportify .csv / YourLibrary.json file path, or press [Ctrl+O] to connect your Spotify account")
	}

	// Prefer official Spotify API if authenticated (supports >100 tracks and private playlists)
	if token != "" {
		switch kind {
		case "playlist":
			if res, apiErr := FetchSpotifyPlaylistAPI(token, id); apiErr == nil {
				return res, nil
			}
		case "album":
			if res, apiErr := FetchSpotifyAlbumAPI(token, id); apiErr == nil {
				return res, nil
			}
		case "track":
			if res, apiErr := FetchSpotifyTrackAPI(token, id); apiErr == nil {
				return res, nil
			}
		}
	}

	// Zero-config public embed page extraction
	switch kind {
	case "playlist", "album", "track", "artist":
	default:
		return nil, fmt.Errorf("unsupported Spotify resource type %q (expected playlist, album, track, or artist)", kind)
	}

	embedURL := fmt.Sprintf("https://open.spotify.com/embed/%s/%s", kind, url.PathEscape(id))
	req, err := http.NewRequest(http.MethodGet, embedURL, nil)
	if err != nil {
		return nil, err
	}
	req.Header.Set("User-Agent", "Mozilla/5.0 (Windows NT 10.0; Win64; x64) AppleWebKit/537.36 (KHTML, like Gecko) Chrome/124.0.0.0 Safari/537.36")
	req.Header.Set("Accept-Language", "en-US,en;q=0.9")

	resp, err := sharedHTTPClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("failed to fetch Spotify page: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode == http.StatusNotFound {
		return nil, errors.New("Spotify playlist/track not found (it may be private — make it public, export CSV, or press [Ctrl+O] to connect Spotify)")
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("Spotify returned HTTP %d", resp.StatusCode)
	}

	body, err := io.ReadAll(io.LimitReader(resp.Body, 4<<20))
	if err != nil {
		return nil, fmt.Errorf("failed reading Spotify response: %w", err)
	}

	res, err := parseSpotifyEmbedHTML(string(body), kind, resolved)
	if err != nil {
		return nil, err
	}
	if kind == "playlist" && len(res.Tracks) >= 100 {
		res.Warning = "Public Spotify preview includes up to 100 tracks. For larger playlists, import an Exportify CSV or connect Spotify (Ctrl+O)."
	}
	return res, nil
}

type spotifyEmbedEntity struct {
	Type     string `json:"type"`
	URI      string `json:"uri"`
	Name     string `json:"name"`
	Title    string `json:"title"`
	Subtitle string `json:"subtitle"`
	Duration int    `json:"duration"`
	Artists  []struct {
		Name string `json:"name"`
	} `json:"artists"`
	TrackList []struct {
		URI      string `json:"uri"`
		Title    string `json:"title"`
		Subtitle string `json:"subtitle"`
		Duration int    `json:"duration"`
	} `json:"trackList"`
}

func parseSpotifyEmbedHTML(htmlBody, kind, sourceURL string) (*ImportPlaylistResult, error) {
	m := nextDataScriptRe.FindStringSubmatch(htmlBody)
	if len(m) < 2 {
		return nil, errors.New("could not find Spotify metadata in page (playlist may be private or unavailable)")
	}

	rawJSON := strings.TrimSpace(m[1])
	var nextData struct {
		Props struct {
			PageProps struct {
				Entity *spotifyEmbedEntity `json:"entity"`
				State  struct {
					Data struct {
						Entity *spotifyEmbedEntity `json:"entity"`
					} `json:"data"`
				} `json:"state"`
			} `json:"pageProps"`
		} `json:"props"`
	}

	if err := json.Unmarshal([]byte(rawJSON), &nextData); err != nil {
		return nil, fmt.Errorf("could not parse Spotify metadata: %w", err)
	}

	entity := nextData.Props.PageProps.State.Data.Entity
	if entity == nil {
		entity = nextData.Props.PageProps.Entity
	}
	if entity == nil {
		return nil, errors.New("Spotify embed did not contain playlist or track data")
	}

	plName := cleanSpaces(firstNonEmpty(entity.Name, entity.Title))
	albumForTracks := ""
	if kind == "album" {
		albumForTracks = plName
	}

	var tracks []OnlineTrack
	if len(entity.TrackList) > 0 {
		for _, item := range entity.TrackList {
			title := cleanSpaces(item.Title)
			if title == "" {
				continue
			}
			artist := cleanSpaces(item.Subtitle)
			id := strings.TrimPrefix(item.URI, "spotify:track:")
			if id == "" || id == item.URI {
				id = slugID(title + "_" + artist)
			}
			tracks = append(tracks, OnlineTrack{
				ID:        "sp_" + id,
				Title:     title,
				Artist:    artist,
				Album:     albumForTracks,
				Duration:  item.Duration / 1000,
				StreamURL: BuildYtSearchQuery(title, artist),
				Source:    "spotify",
			})
		}
	} else if plName != "" {
		// Single track embed
		artists := make([]string, 0, len(entity.Artists))
		for _, a := range entity.Artists {
			if cleanSpaces(a.Name) != "" {
				artists = append(artists, cleanSpaces(a.Name))
			}
		}
		artistStr := strings.Join(artists, ", ")
		if artistStr == "" {
			artistStr = cleanSpaces(entity.Subtitle)
		}
		id := strings.TrimPrefix(entity.URI, "spotify:track:")
		if id == "" || id == entity.URI {
			id = slugID(plName + "_" + artistStr)
		}
		tracks = append(tracks, OnlineTrack{
			ID:        "sp_" + id,
			Title:     plName,
			Artist:    artistStr,
			Duration:  entity.Duration / 1000,
			StreamURL: BuildYtSearchQuery(plName, artistStr),
			Source:    "spotify",
		})
	}

	if len(tracks) == 0 {
		return nil, errors.New("no tracks found in Spotify link (it may be empty or private)")
	}

	if plName == "" {
		plName = "Spotify Playlist"
	}

	return &ImportPlaylistResult{
		PlaylistName: plName,
		Source:       SourceSpotify,
		SourceURL:    sourceURL,
		Tracks:       tracks,
	}, nil
}

// ── Local CSV / JSON File Importer (Exportify CSV, Spotify YourLibrary.json) ─

// ParseImportFile imports tracks from an Exportify CSV, generic CSV, Spotify YourLibrary.json,
// Spotify Playlist1.json, or a simple JSON track array.
func ParseImportFile(rawPath string) (*ImportPlaylistResult, error) {
	cleanPath := normalizeImportInput(rawPath)
	data, err := os.ReadFile(cleanPath)
	if err != nil {
		return nil, fmt.Errorf("cannot read file: %w", err)
	}

	ext := strings.ToLower(filepath.Ext(cleanPath))
	baseName := strings.TrimSuffix(filepath.Base(cleanPath), filepath.Ext(cleanPath))
	if baseName == "" {
		baseName = "Imported Playlist"
	}

	switch ext {
	case ".csv":
		return parseCSVImport(data, baseName, cleanPath)
	case ".json":
		return parseJSONImport(data, baseName, cleanPath)
	default:
		// Try JSON first, then CSV
		if res, jErr := parseJSONImport(data, baseName, cleanPath); jErr == nil && len(res.Tracks) > 0 {
			return res, nil
		}
		return parseCSVImport(data, baseName, cleanPath)
	}
}

func parseCSVImport(data []byte, defaultName, sourcePath string) (*ImportPlaylistResult, error) {
	// Strip UTF-8 BOM if present
	data = bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF})

	reader := csv.NewReader(bytes.NewReader(data))
	reader.FieldsPerRecord = -1
	rows, err := reader.ReadAll()
	if err != nil {
		return nil, fmt.Errorf("CSV parse error: %w", err)
	}
	if len(rows) < 2 {
		return nil, errors.New("CSV file has no track rows")
	}

	colIdx := make(map[string]int, len(rows[0]))
	for i, h := range rows[0] {
		colIdx[strings.ToLower(strings.TrimSpace(h))] = i
	}

	findCol := func(names ...string) int {
		for _, n := range names {
			if idx, ok := colIdx[n]; ok {
				return idx
			}
		}
		return -1
	}

	titleCol := findCol("track name", "title", "name", "song")
	artistCol := findCol("artist name(s)", "artist", "artists", "artist name")
	albumCol := findCol("album name", "album")
	durMsCol := findCol("duration (ms)", "track duration (ms)", "duration_ms")
	durSecCol := findCol("duration", "duration (s)", "seconds")
	urlCol := findCol("url", "youtube url", "stream_url")

	if titleCol == -1 {
		return nil, errors.New("CSV missing 'Track Name' or 'Title' column")
	}

	var tracks []OnlineTrack
	for _, row := range rows[1:] {
		get := func(idx int) string {
			if idx >= 0 && idx < len(row) {
				return cleanSpaces(row[idx])
			}
			return ""
		}
		title := get(titleCol)
		if title == "" {
			continue
		}
		artist := get(artistCol)
		album := get(albumCol)

		dur := 0
		if s := get(durMsCol); s != "" {
			if ms, err := strconv.Atoi(s); err == nil {
				dur = ms / 1000
			}
		} else if s := get(durSecCol); s != "" {
			if sec, err := strconv.Atoi(s); err == nil {
				dur = sec
			}
		}

		streamURL := get(urlCol)
		if streamURL == "" {
			streamURL = BuildYtSearchQuery(title, artist)
		}

		tracks = append(tracks, OnlineTrack{
			ID:        "file_" + slugID(title+"_"+artist),
			Title:     title,
			Artist:    artist,
			Album:     album,
			Duration:  dur,
			StreamURL: streamURL,
			Source:    "file",
		})
	}

	if len(tracks) == 0 {
		return nil, errors.New("no tracks found in CSV file")
	}

	plName := defaultName
	if strings.EqualFold(plName, "liked_songs") || strings.EqualFold(plName, "liked songs") {
		plName = "Spotify Liked Songs"
	}

	return &ImportPlaylistResult{
		PlaylistName: plName,
		Source:       SourceFile,
		SourceURL:    sourcePath,
		Tracks:       tracks,
	}, nil
}

func parseJSONImport(data []byte, defaultName, sourcePath string) (*ImportPlaylistResult, error) {
	data = bytes.TrimPrefix(data, []byte{0xEF, 0xBB, 0xBF})

	// 1. Spotify Account Data: YourLibrary.json -> {"tracks": [{"artist":..., "album":..., "track":..., "uri":...}]}
	var yourLib struct {
		Tracks []struct {
			Artist string `json:"artist"`
			Album  string `json:"album"`
			Track  string `json:"track"`
			URI    string `json:"uri"`
		} `json:"tracks"`
	}
	if err := json.Unmarshal(data, &yourLib); err == nil && len(yourLib.Tracks) > 0 {
		tracks := make([]OnlineTrack, 0, len(yourLib.Tracks))
		for _, t := range yourLib.Tracks {
			title := cleanSpaces(t.Track)
			if title == "" {
				continue
			}
			artist := cleanSpaces(t.Artist)
			tracks = append(tracks, OnlineTrack{
				ID:        "file_" + slugID(title+"_"+artist),
				Title:     title,
				Artist:    artist,
				Album:     cleanSpaces(t.Album),
				StreamURL: BuildYtSearchQuery(title, artist),
				Source:    "file",
			})
		}
		if len(tracks) > 0 {
			return &ImportPlaylistResult{
				PlaylistName: "Spotify Liked Songs",
				Source:       SourceFile,
				SourceURL:    sourcePath,
				Tracks:       tracks,
			}, nil
		}
	}

	// 2. Spotify Account Data: Playlist1.json -> {"playlists": [{"name":..., "items":[{"track":{"trackName":..., "artistName":..., "albumName":...}}]}]}
	var spotifyExport struct {
		Playlists []struct {
			Name  string `json:"name"`
			Items []struct {
				Track *struct {
					TrackName  string `json:"trackName"`
					ArtistName string `json:"artistName"`
					AlbumName  string `json:"albumName"`
				} `json:"track"`
			} `json:"items"`
		} `json:"playlists"`
	}
	if err := json.Unmarshal(data, &spotifyExport); err == nil && len(spotifyExport.Playlists) > 0 {
		var tracks []OnlineTrack
		plName := defaultName
		for _, pl := range spotifyExport.Playlists {
			if len(pl.Items) > 0 && plName == defaultName && cleanSpaces(pl.Name) != "" {
				plName = cleanSpaces(pl.Name)
			}
			for _, item := range pl.Items {
				if item.Track == nil || cleanSpaces(item.Track.TrackName) == "" {
					continue
				}
				title := cleanSpaces(item.Track.TrackName)
				artist := cleanSpaces(item.Track.ArtistName)
				tracks = append(tracks, OnlineTrack{
					ID:        "file_" + slugID(title+"_"+artist),
					Title:     title,
					Artist:    artist,
					Album:     cleanSpaces(item.Track.AlbumName),
					StreamURL: BuildYtSearchQuery(title, artist),
					Source:    "file",
				})
			}
		}
		if len(tracks) > 0 {
			if len(spotifyExport.Playlists) > 1 {
				plName = defaultName
			}
			return &ImportPlaylistResult{
				PlaylistName: plName,
				Source:       SourceFile,
				SourceURL:    sourcePath,
				Tracks:       tracks,
			}, nil
		}
	}

	// 3. Generic JSON array of tracks
	var arr []struct {
		Title    string `json:"title"`
		Artist   string `json:"artist"`
		Album    string `json:"album"`
		Duration int    `json:"duration"`
		URL      string `json:"url"`
	}
	if err := json.Unmarshal(data, &arr); err == nil && len(arr) > 0 {
		tracks := make([]OnlineTrack, 0, len(arr))
		for _, item := range arr {
			title := cleanSpaces(item.Title)
			if title == "" {
				continue
			}
			artist := cleanSpaces(item.Artist)
			streamURL := cleanSpaces(item.URL)
			if streamURL == "" {
				streamURL = BuildYtSearchQuery(title, artist)
			}
			tracks = append(tracks, OnlineTrack{
				ID:        "file_" + slugID(title+"_"+artist),
				Title:     title,
				Artist:    artist,
				Album:     cleanSpaces(item.Album),
				Duration:  item.Duration,
				StreamURL: streamURL,
				Source:    "file",
			})
		}
		if len(tracks) > 0 {
			return &ImportPlaylistResult{
				PlaylistName: defaultName,
				Source:       SourceFile,
				SourceURL:    sourcePath,
				Tracks:       tracks,
			}, nil
		}
	}

	return nil, errors.New("unrecognized JSON track format (supports Spotify YourLibrary.json, Playlist1.json, or [{title, artist}])")
}

func firstNonEmpty(vals ...string) string {
	for _, v := range vals {
		if strings.TrimSpace(v) != "" {
			return v
		}
	}
	return ""
}

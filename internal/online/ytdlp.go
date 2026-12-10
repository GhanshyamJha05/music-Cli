// Package online provides YouTube search and streaming via yt-dlp.
package online

import (
	"bytes"
	"context"
	"crypto/rand"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"math"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"sort"
	"strings"
	"sync"
	"time"

	"github.com/GhanshyamJha05/music-Cli/internal/library"
)

// OnlineTrack is a normalised result from an online search.
type OnlineTrack struct {
	ID        string // source-specific id
	Title     string
	Artist    string
	Album     string
	Duration  int    // seconds
	StreamURL string // YouTube webpage URL
	Source    string // "ytdlp"
}

// TrackToSong converts an OnlineTrack to a library.Song so it can be played
// through the existing queue system.
func TrackToSong(t OnlineTrack) library.Song {
	return library.Song{
		ID:       "online_" + t.ID,
		Title:    t.Title,
		Artist:   t.Artist,
		Album:    t.Album,
		FilePath: t.StreamURL,
		Duration: t.Duration,
		Genre:    TrackGenre(t),
		AddedAt:  "-",
	}
}

// TrackGenre returns a display genre label for an OnlineTrack based on its source.
func TrackGenre(t OnlineTrack) string {
	switch t.Source {
	case "spotify":
		return "Online / Spotify"
	case "ytmusic":
		return "Online / YouTube Music"
	case "file":
		return "Imported"
	default:
		return "Online / YouTube"
	}
}

// resolveBinaryPath checks if name exists on PATH or in the running executable's directory.
func resolveBinaryPath(name string) bool {
	if _, err := exec.LookPath(name); err == nil {
		return true
	}
	if exe, err := os.Executable(); err == nil {
		dir := filepath.Dir(exe)
		target := filepath.Join(dir, name)
		if fi, err := os.Stat(target); err == nil && !fi.IsDir() {
			return true
		}
		if runtime.GOOS == "windows" {
			targetExe := filepath.Join(dir, name+".exe")
			if fi, err := os.Stat(targetExe); err == nil && !fi.IsDir() {
				return true
			}
		}
	}
	return false
}

// YtdlpAvailable checks if yt-dlp is on PATH or next to the executable.
func YtdlpAvailable() bool {
	return resolveBinaryPath("yt-dlp")
}

// FfmpegAvailable checks if ffmpeg is on PATH or next to the executable (required for audio extraction).
func FfmpegAvailable() bool {
	return resolveBinaryPath("ffmpeg")
}

// CheckDeps returns an error describing missing dependencies.
func CheckDeps() error {
	var missing []string
	if !YtdlpAvailable() {
		missing = append(missing, "yt-dlp (install from https://github.com/yt-dlp/yt-dlp)")
	}
	if !FfmpegAvailable() {
		missing = append(missing, "ffmpeg (required for audio extraction)")
	}
	if len(missing) > 0 {
		return fmt.Errorf("missing dependencies: %s", strings.Join(missing, ", "))
	}
	return nil
}

// maxRetries is the number of retry attempts for yt-dlp operations.
const maxRetries = 3

// retryDelay returns an exponential backoff duration for the given attempt.
func retryDelay(attempt int) time.Duration {
	return time.Duration(math.Pow(2, float64(attempt))) * time.Second
}

func ytdlpSearchArgs(maxResults int, query string) []string {
	searchArg := fmt.Sprintf("ytsearch%d:%s", maxResults, query)
	args := []string{
		"--dump-single-json",
		"--no-playlist",
		"--quiet",
		"--no-warnings",
		"--flat-playlist",
	}
	if cookies := DefaultCookiesFile(); cookies != "" {
		args = append(args, "--cookies", cookies)
	}
	return append(args, "--", searchArg)
}

func ytdlpDownloadArgs(outTemplate, webpageURL string) []string {
	args := []string{
		"--extract-audio",
		"--audio-format", "mp3",
		"--audio-quality", "5",
		"--no-playlist",
		"--quiet",
		"--no-warnings",
	}
	if cookies := DefaultCookiesFile(); cookies != "" {
		args = append(args, "--cookies", cookies)
	}
	return append(args, "-o", outTemplate, "--", webpageURL)
}

// YtdlpSearch searches YouTube via yt-dlp and returns up to maxResults tracks.
// It does NOT download audio - it only extracts metadata + URL.
// Retries up to maxRetries times with exponential backoff on transient errors.
func YtdlpSearch(query string, maxResults int) ([]OnlineTrack, error) {
	if err := CheckDeps(); err != nil {
		return nil, err
	}
	if maxResults <= 0 {
		maxResults = 10
	}

	var lastErr error
	for attempt := 0; attempt <= maxRetries; attempt++ {
		if attempt > 0 {
			time.Sleep(retryDelay(attempt - 1))
		}

		ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
		cmd := exec.CommandContext(ctx, "yt-dlp", ytdlpSearchArgs(maxResults, query)...)
		var stdout, stderr bytes.Buffer
		cmd.Stdout = &stdout
		cmd.Stderr = &stderr
		err := cmd.Run()
		cancel()

		if err != nil {
			if ctx.Err() != nil {
				lastErr = fmt.Errorf("yt-dlp search timed out after 60s")
			} else if msg := strings.TrimSpace(stderr.String()); msg != "" {
				lastErr = fmt.Errorf("yt-dlp search error: %s", msg)
			} else {
				lastErr = fmt.Errorf("yt-dlp search error: %w", err)
			}
			continue
		}

		var playlist struct {
			Entries []struct {
				ID       string  `json:"id"`
				Title    string  `json:"title"`
				Uploader string  `json:"uploader"`
				Duration float64 `json:"duration"`
				URL      string  `json:"url"`
			} `json:"entries"`
		}

		if err := json.Unmarshal(stdout.Bytes(), &playlist); err != nil {
			return nil, fmt.Errorf("yt-dlp parse error: %w", err)
		}

		var tracks []OnlineTrack
		for _, e := range playlist.Entries {
			webURL := e.URL
			if webURL == "" {
				webURL = "https://www.youtube.com/watch?v=" + e.ID
			}
			tracks = append(tracks, OnlineTrack{
				ID:        e.ID,
				Title:     e.Title,
				Artist:    e.Uploader,
				Duration:  int(e.Duration),
				StreamURL: webURL,
				Source:    "ytdlp",
			})
		}
		return tracks, nil
	}
	return nil, fmt.Errorf("yt-dlp search failed after %d retries: %w", maxRetries, lastErr)
}

// CacheDir returns the directory used for cached online audio downloads.
func CacheDir() string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return filepath.Join(".music-Cli", "cache")
	}
	return filepath.Join(home, ".music-Cli", "cache")
}

type downloadFlight struct {
	done chan struct{}
	path string
	err  error
}

var (
	downloadMu sync.Mutex
	inFlight   = make(map[string]*downloadFlight)
)

func cachedAudioPath(cacheDir, key string) string {
	return filepath.Join(cacheDir, "ytdlp_"+slugID(key)+".mp3")
}

func isPermanentYtdlpError(stderr string) bool {
	lower := strings.ToLower(stderr)
	permanent := []string{
		"video unavailable",
		"private video",
		"this video has been removed",
		"unsupported url",
		"sign in to confirm",
		"not a bot",
		"members-only",
		"copyright",
	}
	for _, p := range permanent {
		if strings.Contains(lower, p) {
			return true
		}
	}
	return false
}

func formatYtdlpDownloadError(stderr string, usedCookies bool) error {
	lower := strings.ToLower(stderr)
	if strings.Contains(lower, "sign in to confirm") || strings.Contains(lower, "not a bot") ||
		strings.Contains(lower, "private video") || strings.Contains(lower, "sign in") {
		if usedCookies {
			return fmt.Errorf("YouTube rejected saved cookies (session expired?) — open [7] Import -> [Ctrl+K] to refresh cookies")
		}
		return fmt.Errorf("YouTube requires sign-in/cookies to stream this track — open [7] Import -> [Ctrl+K] to save cookies")
	}
	return fmt.Errorf("yt-dlp download error: %s", stderr)
}

// PrefetchTrack warms the local audio cache in the background for upcoming queue items.
func PrefetchTrack(webpageURL string) {
	if strings.TrimSpace(webpageURL) == "" || CheckDeps() != nil {
		return
	}
	_, _ = YtdlpDownloadTemp(webpageURL)
}

// YtdlpDownloadTemp resolves a YouTube URL or ytsearch1 query to a cached MP3 file path.
// Reuses existing cached files, deduplicates concurrent downloads via singleflight,
// and retries transient errors with exponential backoff.
func YtdlpDownloadTemp(webpageURL string) (string, error) {
	if err := CheckDeps(); err != nil {
		return "", err
	}

	cacheDir := CacheDir()
	_ = os.MkdirAll(cacheDir, 0755)
	targetPath := cachedAudioPath(cacheDir, webpageURL)

	// Fast path: cache hit
	if info, err := os.Stat(targetPath); err == nil && !info.IsDir() && info.Size() > 0 {
		now := time.Now()
		_ = os.Chtimes(targetPath, now, now)
		return targetPath, nil
	}

	// Singleflight deduplication (shares in-progress prefetch or concurrent request)
	downloadMu.Lock()
	if flight, ok := inFlight[webpageURL]; ok {
		downloadMu.Unlock()
		<-flight.done
		return flight.path, flight.err
	}
	flight := &downloadFlight{done: make(chan struct{})}
	inFlight[webpageURL] = flight
	downloadMu.Unlock()

	defer func() {
		downloadMu.Lock()
		delete(inFlight, webpageURL)
		downloadMu.Unlock()
		close(flight.done)
	}()

	// Re-check cache after acquiring flight slot
	if info, err := os.Stat(targetPath); err == nil && !info.IsDir() && info.Size() > 0 {
		now := time.Now()
		_ = os.Chtimes(targetPath, now, now)
		flight.path = targetPath
		return targetPath, nil
	}

	var lastErr error
	for attempt := 0; attempt <= maxRetries; attempt++ {
		if attempt > 0 {
			time.Sleep(retryDelay(attempt - 1))
		}

		// Use a random temp name to prevent symlink attacks and parallel download collisions
		randBytes := make([]byte, 8)
		_, _ = rand.Read(randBytes)
		outTemplate := filepath.Join(cacheDir, fmt.Sprintf("ytdlp_tmp_%s.%%(ext)s", hex.EncodeToString(randBytes)))

		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Minute)
		dlArgs := ytdlpDownloadArgs(outTemplate, webpageURL)
		usedCookies := DefaultCookiesFile() != ""
		cmd := exec.CommandContext(ctx, "yt-dlp", dlArgs...)
		var stderr bytes.Buffer
		cmd.Stderr = &stderr
		err := cmd.Run()
		cancel()

		errText := strings.TrimSpace(stderr.String())
		if err != nil {
			// Clean up any partial temp files from failed attempt
			if partials, gErr := filepath.Glob(strings.Replace(outTemplate, "%(ext)s", "*", 1)); gErr == nil {
				for _, p := range partials {
					_ = os.Remove(p)
				}
			}
			if ctx.Err() != nil {
				lastErr = fmt.Errorf("yt-dlp download timed out after 3 minutes")
			} else if errText != "" {
				lastErr = formatYtdlpDownloadError(errText, usedCookies)
				if isPermanentYtdlpError(errText) {
					flight.err = lastErr
					return "", lastErr
				}
			} else {
				lastErr = fmt.Errorf("yt-dlp download error: %w", err)
			}
			continue
		}

		// Find the file that was actually written and atomically promote to cache key
		downloaded := ""
		if matches, gErr := filepath.Glob(strings.Replace(outTemplate, "%(ext)s", "*", 1)); gErr == nil && len(matches) > 0 {
			downloaded = matches[0]
		} else {
			mp3Path := strings.Replace(outTemplate, "%(ext)s", "mp3", 1)
			if _, statErr := os.Stat(mp3Path); statErr == nil {
				downloaded = mp3Path
			}
		}
		if downloaded == "" {
			lastErr = fmt.Errorf("downloaded file not found")
			continue
		}

		if strings.EqualFold(filepath.Ext(downloaded), ".mp3") {
			if renErr := os.Rename(downloaded, targetPath); renErr == nil {
				flight.path = targetPath
				return targetPath, nil
			}
			// If rename failed (e.g. target appeared concurrently), verify target
			if info, statErr := os.Stat(targetPath); statErr == nil && info.Size() > 0 {
				_ = os.Remove(downloaded)
				flight.path = targetPath
				return targetPath, nil
			}
		}
		flight.path = downloaded
		return downloaded, nil
	}
	flight.err = fmt.Errorf("yt-dlp download failed after %d retries: %w", maxRetries, lastErr)
	return "", flight.err
}

// CleanCache removes cached files older than 7 days, or trims total cache size if it exceeds 500 MB.
// It respects the provided context for cancellation/timeout.
// Skips files that are locked or permission-denied (common on Windows).
func CleanCache(ctx context.Context) {
	cacheDir := CacheDir()
	entries, err := os.ReadDir(cacheDir)
	if err != nil {
		return // dir doesn't exist or can't be read — nothing to do
	}

	type fileEntry struct {
		path    string
		size    int64
		modTime time.Time
	}

	var files []fileEntry
	var totalSize int64
	cutoff := time.Now().Add(-7 * 24 * time.Hour)

	for _, e := range entries {
		select {
		case <-ctx.Done():
			return
		default:
		}
		if e.IsDir() {
			continue
		}
		info, err := e.Info()
		if err != nil {
			continue // can't stat — skip
		}
		path := filepath.Join(cacheDir, e.Name())
		if info.ModTime().Before(cutoff) {
			// Older than 7 days, remove immediately
			_ = os.Remove(path)
		} else {
			files = append(files, fileEntry{
				path:    path,
				size:    info.Size(),
				modTime: info.ModTime(),
			})
			totalSize += info.Size()
		}
	}

	// Limit total cache size to 500 MB max. Evict oldest files first if exceeded.
	const maxCacheBytes int64 = 500 * 1024 * 1024
	if totalSize > maxCacheBytes {
		sort.Slice(files, func(i, j int) bool {
			return files[i].modTime.Before(files[j].modTime)
		})
		for _, f := range files {
			if totalSize <= maxCacheBytes {
				break
			}
			if err := os.Remove(f.path); err == nil {
				totalSize -= f.size
			}
		}
	}
}

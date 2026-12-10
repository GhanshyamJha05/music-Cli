package online

import (
	"os"
	"path/filepath"
	"testing"
)

func TestYtdlpAvailableSkip(t *testing.T) {
	// This test documents the dependency-check behavior.
	// It passes regardless of whether yt-dlp is installed; if it's not,
	// online features are correctly reported as unavailable.
	available := YtdlpAvailable()
	t.Logf("yt-dlp available: %v", available)

	if !available {
		t.Skip("yt-dlp not installed — skipping yt-dlp dependent tests")
	}
}

func TestFfmpegAvailableSkip(t *testing.T) {
	available := FfmpegAvailable()
	t.Logf("ffmpeg available: %v", available)

	if !available {
		t.Skip("ffmpeg not installed — skipping ffmpeg dependent tests")
	}
}

func TestCheckDepsMissing(t *testing.T) {
	// CheckDeps returns an error describing missing dependencies.
	// We can't control the environment, so just verify it returns either
	// nil or an error containing the dependency names.
	err := CheckDeps()
	if err != nil {
		t.Logf("CheckDeps reported missing: %v", err)
		// The error should mention yt-dlp and/or ffmpeg
		msg := err.Error()
		if !contains(msg, "yt-dlp") && !contains(msg, "ffmpeg") {
			t.Fatalf("CheckDeps error should mention yt-dlp or ffmpeg, got: %s", msg)
		}
	}
}

func TestTrackToSong(t *testing.T) {
	track := OnlineTrack{
		ID:        "abc123",
		Title:     "Test Title",
		Artist:    "Test Artist",
		Album:     "Test Album",
		Duration:  180,
		StreamURL: "https://www.youtube.com/watch?v=abc123",
		Source:    "ytdlp",
	}

	song := TrackToSong(track)
	if song.ID != "online_abc123" {
		t.Fatalf("expected ID online_abc123, got %s", song.ID)
	}
	if song.Title != "Test Title" {
		t.Fatalf("expected title Test Title, got %s", song.Title)
	}
	if song.Artist != "Test Artist" {
		t.Fatalf("expected artist Test Artist, got %s", song.Artist)
	}
	if song.Album != "Test Album" {
		t.Fatalf("expected album Test Album, got %s", song.Album)
	}
	if song.Duration != 180 {
		t.Fatalf("expected duration 180, got %d", song.Duration)
	}
	if song.FilePath != "https://www.youtube.com/watch?v=abc123" {
		t.Fatalf("expected FilePath to be the stream URL, got %s", song.FilePath)
	}
	if song.Genre != "Online / YouTube" {
		t.Fatalf("expected genre Online / YouTube, got %s", song.Genre)
	}
}

func TestGenresNonEmpty(t *testing.T) {
	if len(Genres) == 0 {
		t.Fatal("Genres list should not be empty")
	}
	for _, g := range Genres {
		if g.Name == "" {
			t.Fatal("genre should have a non-empty name")
		}
		if g.Query == "" {
			t.Fatalf("genre %s should have a non-empty query", g.Name)
		}
	}
}

func contains(s, substr string) bool {
	for i := 0; i+len(substr) <= len(s); i++ {
		if s[i:i+len(substr)] == substr {
			return true
		}
	}
	return false
}

func TestYtdlpArgsIncludeCookiesWhenPresent(t *testing.T) {
	tmpHome := t.TempDir()
	t.Setenv("USERPROFILE", tmpHome)
	t.Setenv("HOME", tmpHome)

	// Without cookies.txt: no --cookies flag
	argsNoCookie := ytdlpDownloadArgs("out.%(ext)s", "https://music.youtube.com/watch?v=abc")
	for _, a := range argsNoCookie {
		if a == "--cookies" {
			t.Fatalf("did not expect --cookies when cookies.txt does not exist")
		}
	}

	// Create cookies.txt: --cookies flag must be included for both download and search
	cookieDir := filepath.Join(tmpHome, ".music-Cli")
	if err := os.MkdirAll(cookieDir, 0755); err != nil {
		t.Fatal(err)
	}
	cookiePath := filepath.Join(cookieDir, "cookies.txt")
	if err := os.WriteFile(cookiePath, []byte("# Netscape HTTP Cookie File\n"), 0600); err != nil {
		t.Fatal(err)
	}

	argsWithCookie := ytdlpDownloadArgs("out.%(ext)s", "https://music.youtube.com/watch?v=abc")
	found := false
	for i := 0; i < len(argsWithCookie)-1; i++ {
		if argsWithCookie[i] == "--cookies" && argsWithCookie[i+1] == cookiePath {
			found = true
			break
		}
	}
	if !found {
		t.Fatalf("expected --cookies %q in download args, got %v", cookiePath, argsWithCookie)
	}

	searchArgs := ytdlpSearchArgs(5, "lofi")
	foundSearch := false
	for i := 0; i < len(searchArgs)-1; i++ {
		if searchArgs[i] == "--cookies" && searchArgs[i+1] == cookiePath {
			foundSearch = true
			break
		}
	}
	if !foundSearch {
		t.Fatalf("expected --cookies %q in search args, got %v", cookiePath, searchArgs)
	}
}

func TestFormatYtdlpDownloadErrorBotCheck(t *testing.T) {
	errNoCookies := formatYtdlpDownloadError("ERROR: [youtube] abc: Sign in to confirm you're not a bot", false)
	if !contains(errNoCookies.Error(), "Ctrl+K") {
		t.Errorf("expected actionable Ctrl+K hint, got %v", errNoCookies)
	}
	errWithCookies := formatYtdlpDownloadError("ERROR: [youtube] abc: Sign in to confirm you're not a bot", true)
	if !contains(errWithCookies.Error(), "expired") {
		t.Errorf("expected expired cookie hint when cookies were used, got %v", errWithCookies)
	}
}

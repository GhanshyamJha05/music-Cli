package online

import (
	"context"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net"
	"net/http"
	"net/url"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"sync"
	"time"
)

var spotifyAuthMu sync.Mutex

const (
	spotifyRedirectURI = "http://127.0.0.1:8888/callback"
	spotifyScopes      = "user-library-read playlist-read-private playlist-read-collaborative"
)

// SpotifyAuth stores Spotify OAuth PKCE credentials and tokens locally.
type SpotifyAuth struct {
	ClientID     string `json:"client_id"`
	AccessToken  string `json:"access_token"`
	RefreshToken string `json:"refresh_token"`
	ExpiresAt    int64  `json:"expires_at"` // Unix timestamp
}

func spotifyAuthPath() string {
	home, err := os.UserHomeDir()
	if err != nil || home == "" {
		return filepath.Join(".music-Cli", "spotify_auth.json")
	}
	return filepath.Join(home, ".music-Cli", "spotify_auth.json")
}

// LoadSpotifyAuth reads stored Spotify OAuth tokens if present.
func LoadSpotifyAuth() (*SpotifyAuth, error) {
	data, err := os.ReadFile(spotifyAuthPath())
	if err != nil {
		return nil, err
	}
	var auth SpotifyAuth
	if err := json.Unmarshal(data, &auth); err != nil {
		return nil, err
	}
	return &auth, nil
}

// SaveSpotifyAuth persists Spotify OAuth tokens to disk with restricted permissions.
func SaveSpotifyAuth(auth *SpotifyAuth) error {
	p := spotifyAuthPath()
	if err := os.MkdirAll(filepath.Dir(p), 0755); err != nil {
		return err
	}
	data, err := json.MarshalIndent(auth, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(p, data, 0600)
}

// ClearSpotifyAuth removes saved Spotify OAuth tokens.
func ClearSpotifyAuth() error {
	err := os.Remove(spotifyAuthPath())
	if os.IsNotExist(err) {
		return nil
	}
	return err
}

// HasSpotifyAuth returns true if a Spotify refresh or valid access token is saved.
func HasSpotifyAuth() bool {
	auth, err := LoadSpotifyAuth()
	if err != nil || auth == nil {
		return false
	}
	return auth.RefreshToken != "" || (auth.AccessToken != "" && time.Now().Unix() < auth.ExpiresAt-30)
}

// GetValidSpotifyToken returns an active Spotify access token, refreshing it if needed.
func GetValidSpotifyToken() (string, error) {
	spotifyAuthMu.Lock()
	defer spotifyAuthMu.Unlock()

	auth, err := LoadSpotifyAuth()
	if err != nil {
		return "", err
	}
	if auth.AccessToken != "" && time.Now().Unix() < auth.ExpiresAt-60 {
		return auth.AccessToken, nil
	}
	if auth.RefreshToken == "" || auth.ClientID == "" {
		return "", errors.New("spotify token expired; please reconnect")
	}
	refreshed, err := refreshSpotifyToken(auth.ClientID, auth.RefreshToken)
	if err != nil {
		return "", err
	}
	if refreshed.RefreshToken == "" {
		refreshed.RefreshToken = auth.RefreshToken
	}
	refreshed.ClientID = auth.ClientID
	_ = SaveSpotifyAuth(refreshed)
	return refreshed.AccessToken, nil
}

func generatePKCE() (verifier, challenge string, err error) {
	b := make([]byte, 32)
	if _, err := rand.Read(b); err != nil {
		return "", "", err
	}
	verifier = base64.RawURLEncoding.EncodeToString(b)
	sum := sha256.Sum256([]byte(verifier))
	challenge = base64.RawURLEncoding.EncodeToString(sum[:])
	return verifier, challenge, nil
}

func openBrowser(targetURL string) error {
	switch runtime.GOOS {
	case "windows":
		return exec.Command("rundll32", "url.dll,FileProtocolHandler", targetURL).Start()
	case "darwin":
		return exec.Command("open", targetURL).Start()
	default:
		return exec.Command("xdg-open", targetURL).Start()
	}
}

// StartSpotifyPKCE runs an OAuth 2.0 PKCE login flow via http://127.0.0.1:8888/callback.
func StartSpotifyPKCE(ctx context.Context, clientID string) (*SpotifyAuth, error) {
	clientID = strings.TrimSpace(clientID)
	if clientID == "" {
		return nil, errors.New("Spotify Client ID is required")
	}

	verifier, challenge, err := generatePKCE()
	if err != nil {
		return nil, err
	}
	stateBytes := make([]byte, 16)
	_, _ = rand.Read(stateBytes)
	expectedState := hex.EncodeToString(stateBytes)

	ln, err := net.Listen("tcp", "127.0.0.1:8888")
	if err != nil {
		return nil, fmt.Errorf("cannot listen on 127.0.0.1:8888 for OAuth callback: %w", err)
	}

	codeCh := make(chan string, 1)
	errCh := make(chan error, 1)

	mux := http.NewServeMux()
	mux.HandleFunc("/callback", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		if errParam := q.Get("error"); errParam != "" {
			w.Header().Set("Content-Type", "text/html; charset=utf-8")
			_, _ = io.WriteString(w, "<h3>Spotify authorization denied</h3><p>You can close this tab and return to music-Cli.</p>")
			select {
			case errCh <- fmt.Errorf("spotify authorization failed: %s", errParam):
			default:
			}
			return
		}
		if q.Get("state") != expectedState {
			http.Error(w, "Invalid OAuth state", http.StatusBadRequest)
			return
		}
		code := q.Get("code")
		if code == "" {
			http.Error(w, "Missing authorization code", http.StatusBadRequest)
			return
		}
		w.Header().Set("Content-Type", "text/html; charset=utf-8")
		_, _ = io.WriteString(w, "<h3>Spotify connected!</h3><p>You can close this tab and return to music-Cli.</p>")
		select {
		case codeCh <- code:
		default:
		}
	})

	srv := &http.Server{Handler: mux}
	go func() {
		if serveErr := srv.Serve(ln); serveErr != nil && !errors.Is(serveErr, http.ErrServerClosed) {
			select {
			case errCh <- serveErr:
			default:
			}
		}
	}()
	defer func() {
		shutdownCtx, cancel := context.WithTimeout(context.Background(), 2*time.Second)
		defer cancel()
		_ = srv.Shutdown(shutdownCtx)
	}()

	params := url.Values{}
	params.Set("client_id", clientID)
	params.Set("response_type", "code")
	params.Set("redirect_uri", spotifyRedirectURI)
	params.Set("code_challenge_method", "S256")
	params.Set("code_challenge", challenge)
	params.Set("scope", spotifyScopes)
	params.Set("state", expectedState)
	authURL := "https://accounts.spotify.com/authorize?" + params.Encode()

	if err := openBrowser(authURL); err != nil {
		return nil, fmt.Errorf("could not open browser (%v) — visit manually: %s", err, authURL)
	}

	select {
	case <-ctx.Done():
		return nil, errors.New("Spotify login cancelled or timed out")
	case err := <-errCh:
		return nil, err
	case code := <-codeCh:
		auth, err := exchangeSpotifyCode(clientID, code, verifier)
		if err != nil {
			return nil, err
		}
		if err := SaveSpotifyAuth(auth); err != nil {
			return nil, fmt.Errorf("failed to save Spotify token: %w", err)
		}
		return auth, nil
	}
}

func exchangeSpotifyCode(clientID, code, verifier string) (*SpotifyAuth, error) {
	form := url.Values{}
	form.Set("client_id", clientID)
	form.Set("grant_type", "authorization_code")
	form.Set("code", code)
	form.Set("redirect_uri", spotifyRedirectURI)
	form.Set("code_verifier", verifier)
	return postSpotifyToken(clientID, form)
}

func refreshSpotifyToken(clientID, refreshToken string) (*SpotifyAuth, error) {
	form := url.Values{}
	form.Set("client_id", clientID)
	form.Set("grant_type", "refresh_token")
	form.Set("refresh_token", refreshToken)
	return postSpotifyToken(clientID, form)
}

func postSpotifyToken(clientID string, form url.Values) (*SpotifyAuth, error) {
	req, err := http.NewRequest(http.MethodPost, "https://accounts.spotify.com/api/token", strings.NewReader(form.Encode()))
	if err != nil {
		return nil, err
	}
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")

	resp, err := sharedHTTPClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return nil, err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return nil, fmt.Errorf("spotify token error (%d): %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}

	var tokenResp struct {
		AccessToken  string `json:"access_token"`
		RefreshToken string `json:"refresh_token"`
		ExpiresIn    int64  `json:"expires_in"`
	}
	if err := json.Unmarshal(body, &tokenResp); err != nil {
		return nil, err
	}
	return &SpotifyAuth{
		ClientID:     clientID,
		AccessToken:  tokenResp.AccessToken,
		RefreshToken: tokenResp.RefreshToken,
		ExpiresAt:    time.Now().Unix() + tokenResp.ExpiresIn,
	}, nil
}

type spotifyAPITrack struct {
	ID         string `json:"id"`
	Name       string `json:"name"`
	DurationMs int    `json:"duration_ms"`
	Album      struct {
		Name string `json:"name"`
	} `json:"album"`
	Artists []struct {
		Name string `json:"name"`
	} `json:"artists"`
}

func spotifyAPIGet(endpoint, token string, out any) error {
	req, err := http.NewRequest(http.MethodGet, endpoint, nil)
	if err != nil {
		return err
	}
	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := sharedHTTPClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 8<<20))
	if err != nil {
		return err
	}
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("spotify API error (%d): %s", resp.StatusCode, strings.TrimSpace(string(body)))
	}
	return json.Unmarshal(body, out)
}

func apiTrackToOnline(t spotifyAPITrack, albumOverride string) OnlineTrack {
	artists := make([]string, 0, len(t.Artists))
	for _, a := range t.Artists {
		if strings.TrimSpace(a.Name) != "" {
			artists = append(artists, strings.TrimSpace(a.Name))
		}
	}
	artistStr := strings.Join(artists, ", ")
	albumName := t.Album.Name
	if albumName == "" {
		albumName = albumOverride
	}
	id := t.ID
	if id == "" {
		id = slugID(t.Name + "_" + artistStr)
	}
	return OnlineTrack{
		ID:        "sp_" + id,
		Title:     t.Name,
		Artist:    artistStr,
		Album:     albumName,
		Duration:  t.DurationMs / 1000,
		StreamURL: BuildYtSearchQuery(t.Name, artistStr),
		Source:    "spotify",
	}
}

// FetchSpotifyLikedSongsAPI fetches all liked songs for an authenticated Spotify user.
func FetchSpotifyLikedSongsAPI(token string) (*ImportPlaylistResult, error) {
	var tracks []OnlineTrack
	nextURL := "https://api.spotify.com/v1/me/tracks?limit=50"
	for nextURL != "" {
		var page struct {
			Items []struct {
				Track *spotifyAPITrack `json:"track"`
			} `json:"items"`
			Next string `json:"next"`
		}
		if err := spotifyAPIGet(nextURL, token, &page); err != nil {
			return nil, err
		}
		for _, item := range page.Items {
			if item.Track == nil || strings.TrimSpace(item.Track.Name) == "" {
				continue
			}
			tracks = append(tracks, apiTrackToOnline(*item.Track, ""))
		}
		nextURL = page.Next
	}
	return &ImportPlaylistResult{
		PlaylistName: "Spotify Liked Songs",
		Source:       SourceSpotify,
		SourceURL:    "https://open.spotify.com/collection/tracks",
		Tracks:       tracks,
	}, nil
}

// FetchSpotifyPlaylistAPI fetches a full Spotify playlist via Web API (supports >100 tracks & private playlists).
func FetchSpotifyPlaylistAPI(token, playlistID string) (*ImportPlaylistResult, error) {
	var meta struct {
		Name string `json:"name"`
	}
	if err := spotifyAPIGet("https://api.spotify.com/v1/playlists/"+url.PathEscape(playlistID)+"?fields=name", token, &meta); err != nil {
		return nil, err
	}

	var tracks []OnlineTrack
	nextURL := "https://api.spotify.com/v1/playlists/" + url.PathEscape(playlistID) + "/tracks?limit=100"
	for nextURL != "" {
		var page struct {
			Items []struct {
				Track *spotifyAPITrack `json:"track"`
			} `json:"items"`
			Next string `json:"next"`
		}
		if err := spotifyAPIGet(nextURL, token, &page); err != nil {
			return nil, err
		}
		for _, item := range page.Items {
			if item.Track == nil || strings.TrimSpace(item.Track.Name) == "" {
				continue
			}
			tracks = append(tracks, apiTrackToOnline(*item.Track, ""))
		}
		nextURL = page.Next
	}
	name := strings.TrimSpace(meta.Name)
	if name == "" {
		name = "Spotify Playlist"
	}
	return &ImportPlaylistResult{
		PlaylistName: name,
		Source:       SourceSpotify,
		SourceURL:    "https://open.spotify.com/playlist/" + playlistID,
		Tracks:       tracks,
	}, nil
}

// FetchSpotifyAlbumAPI fetches all tracks of a Spotify album via Web API.
func FetchSpotifyAlbumAPI(token, albumID string) (*ImportPlaylistResult, error) {
	var meta struct {
		Name string `json:"name"`
	}
	if err := spotifyAPIGet("https://api.spotify.com/v1/albums/"+url.PathEscape(albumID), token, &meta); err != nil {
		return nil, err
	}

	var tracks []OnlineTrack
	nextURL := "https://api.spotify.com/v1/albums/" + url.PathEscape(albumID) + "/tracks?limit=50"
	for nextURL != "" {
		var page struct {
			Items []spotifyAPITrack `json:"items"`
			Next  string            `json:"next"`
		}
		if err := spotifyAPIGet(nextURL, token, &page); err != nil {
			return nil, err
		}
		for _, item := range page.Items {
			if strings.TrimSpace(item.Name) == "" {
				continue
			}
			tracks = append(tracks, apiTrackToOnline(item, meta.Name))
		}
		nextURL = page.Next
	}
	name := strings.TrimSpace(meta.Name)
	if name == "" {
		name = "Spotify Album"
	}
	return &ImportPlaylistResult{
		PlaylistName: name,
		Source:       SourceSpotify,
		SourceURL:    "https://open.spotify.com/album/" + albumID,
		Tracks:       tracks,
	}, nil
}

// FetchSpotifyTrackAPI fetches a single Spotify track via Web API.
func FetchSpotifyTrackAPI(token, trackID string) (*ImportPlaylistResult, error) {
	var tr spotifyAPITrack
	if err := spotifyAPIGet("https://api.spotify.com/v1/tracks/"+url.PathEscape(trackID), token, &tr); err != nil {
		return nil, err
	}
	track := apiTrackToOnline(tr, "")
	return &ImportPlaylistResult{
		PlaylistName: track.Title,
		Source:       SourceSpotify,
		SourceURL:    "https://open.spotify.com/track/" + trackID,
		Tracks:       []OnlineTrack{track},
	}, nil
}

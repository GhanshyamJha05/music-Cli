package online

import (
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestDetectImportTargetAndLooksLikeURL(t *testing.T) {
	cases := []struct {
		input      string
		wantSource ImportSource
		wantIsURL  bool
	}{
		{"https://music.youtube.com/playlist?list=LM", SourceYTMusic, true},
		{"music.youtube.com/playlist?list=PL123", SourceYTMusic, true},
		{"https://www.youtube.com/playlist?list=PL123", SourceYouTube, true},
		{"https://youtu.be/dQw4w9WgXcQ", SourceYouTube, true},
		{"https://open.spotify.com/playlist/37i9dQZF1DXcBWIGoYBM5M", SourceSpotify, true},
		{"open.spotify.com/intl-en/track/abc123", SourceSpotify, true},
		{"spotify:playlist:37i9dQZF1DXcBWIGoYBM5M", SourceSpotify, true},
		{"https://spotify.link/abc123", SourceSpotify, true},
		{"daft punk get lucky", SourceOther, false},
	}

	for _, c := range cases {
		if got := DetectImportTarget(c.input); got != c.wantSource {
			t.Errorf("DetectImportTarget(%q) = %q, want %q", c.input, got, c.wantSource)
		}
		if got := LooksLikeImportURL(c.input); got != c.wantIsURL {
			t.Errorf("LooksLikeImportURL(%q) = %v, want %v", c.input, got, c.wantIsURL)
		}
	}
}

func TestParseSpotifyResource(t *testing.T) {
	cases := []struct {
		url      string
		wantKind string
		wantID   string
	}{
		{"https://open.spotify.com/playlist/37i9dQZF1DXcBWIGoYBM5M?si=xyz", "playlist", "37i9dQZF1DXcBWIGoYBM5M"},
		{"https://open.spotify.com/intl-en/album/4aawyAB9vmqN3uQ7FjRGTy", "album", "4aawyAB9vmqN3uQ7FjRGTy"},
		{"https://open.spotify.com/embed/track/11dFghVXANMlKmJXsNCbNl", "track", "11dFghVXANMlKmJXsNCbNl"},
		{"spotify:playlist:37i9dQZF1DX0XUsuxWHRQd", "playlist", "37i9dQZF1DX0XUsuxWHRQd"},
		{"https://open.spotify.com/collection/tracks", "collection", "tracks"},
	}

	for _, c := range cases {
		kind, id, err := parseSpotifyResource(c.url)
		if err != nil {
			t.Fatalf("parseSpotifyResource(%q) unexpected error: %v", c.url, err)
		}
		if kind != c.wantKind || id != c.wantID {
			t.Errorf("parseSpotifyResource(%q) = (%q, %q), want (%q, %q)", c.url, kind, id, c.wantKind, c.wantID)
		}
	}
}

func TestParseSpotifyEmbedHTMLPlaylistAndTrack(t *testing.T) {
	playlistHTML := `<!doctype html><html><head></head><body>
<script id="__NEXT_DATA__" type="application/json">{
  "props": {
    "pageProps": {
      "state": {
        "data": {
          "entity": {
            "type": "playlist",
            "name": "Late Night Coding",
            "trackList": [
              {"uri": "spotify:track:t1", "title": "Midnight City", "subtitle": "M83", "duration": 243000},
              {"uri": "spotify:track:t2", "title": "Resonance", "subtitle": "HOME\u00a0", "duration": 212000}
            ]
          }
        }
      }
    }
  }
}</script></body></html>`

	res, err := parseSpotifyEmbedHTML(playlistHTML, "playlist", "https://open.spotify.com/playlist/abc")
	if err != nil {
		t.Fatalf("parseSpotifyEmbedHTML playlist failed: %v", err)
	}
	if res.PlaylistName != "Late Night Coding" {
		t.Fatalf("expected playlist name 'Late Night Coding', got %q", res.PlaylistName)
	}
	if len(res.Tracks) != 2 {
		t.Fatalf("expected 2 tracks, got %d", len(res.Tracks))
	}
	if res.Tracks[0].StreamURL != "ytsearch1:M83 - Midnight City" {
		t.Errorf("unexpected StreamURL: %q", res.Tracks[0].StreamURL)
	}
	if res.Tracks[1].Artist != "HOME" || res.Tracks[1].Duration != 212 {
		t.Errorf("unexpected track 2: %+v", res.Tracks[1])
	}

	trackHTML := `<script id="__NEXT_DATA__" type="application/json">{
  "props": {
    "pageProps": {
      "entity": {
        "type": "track",
        "uri": "spotify:track:single1",
        "name": "Blinding Lights",
        "artists": [{"name": "The Weeknd"}],
        "duration": 200040
      }
    }
  }
}</script>`

	resTrack, err := parseSpotifyEmbedHTML(trackHTML, "track", "https://open.spotify.com/track/single1")
	if err != nil {
		t.Fatalf("parseSpotifyEmbedHTML track failed: %v", err)
	}
	if len(resTrack.Tracks) != 1 || resTrack.Tracks[0].Artist != "The Weeknd" || resTrack.Tracks[0].Duration != 200 {
		t.Fatalf("unexpected single track result: %+v", resTrack)
	}
}

func TestParseYtdlpPlaylistJSON(t *testing.T) {
	raw := []byte(`{
		"id": "LM",
		"title": "",
		"entries": [
			{"id": "vid1", "title": "Instant Crush", "channel": "Daft Punk - Topic", "duration": 337},
			{"id": "vid2", "title": "[Private video]", "channel": "", "duration": 0},
			{"id": "vid3", "title": "Nightcall", "uploader": "Kavinsky", "duration": 258, "webpage_url": "https://music.youtube.com/watch?v=vid3"}
		]
	}`)

	res, err := parseYtdlpPlaylistJSON(raw, "https://music.youtube.com/playlist?list=LM", SourceYTMusic)
	if err != nil {
		t.Fatalf("parseYtdlpPlaylistJSON failed: %v", err)
	}
	if res.PlaylistName != "YouTube Music Liked" {
		t.Errorf("expected fallback name 'YouTube Music Liked', got %q", res.PlaylistName)
	}
	if len(res.Tracks) != 2 {
		t.Fatalf("expected 2 valid tracks (private skipped), got %d", len(res.Tracks))
	}
	if res.Tracks[0].Artist != "Daft Punk" {
		t.Errorf("expected '- Topic' stripped to 'Daft Punk', got %q", res.Tracks[0].Artist)
	}
	if res.Tracks[0].StreamURL != "https://music.youtube.com/watch?v=vid1" {
		t.Errorf("expected ytmusic watch URL, got %q", res.Tracks[0].StreamURL)
	}
	if TrackGenre(res.Tracks[0]) != "Online / YouTube Music" {
		t.Errorf("expected Online / YouTube Music genre, got %q", TrackGenre(res.Tracks[0]))
	}
}

func TestParseImportFileCSVAndJSON(t *testing.T) {
	tmpDir := t.TempDir()

	// 1. Exportify CSV
	csvPath := filepath.Join(tmpDir, "liked_songs.csv")
	csvData := "\xef\xbb\xbfTrack Name,Artist Name(s),Album Name,Duration (ms)\nLevitating,Dua Lipa,Future Nostalgia,203000\n"
	if err := os.WriteFile(csvPath, []byte(csvData), 0644); err != nil {
		t.Fatal(err)
	}
	csvRes, err := ParseImportFile(`"` + csvPath + `"`)
	if err != nil {
		t.Fatalf("ParseImportFile CSV failed: %v", err)
	}
	if csvRes.PlaylistName != "Spotify Liked Songs" || len(csvRes.Tracks) != 1 {
		t.Fatalf("unexpected CSV result: %+v", csvRes)
	}
	if csvRes.Tracks[0].Duration != 203 || csvRes.Tracks[0].StreamURL != "ytsearch1:Dua Lipa - Levitating" {
		t.Errorf("unexpected CSV track: %+v", csvRes.Tracks[0])
	}

	// 2. Spotify YourLibrary.json
	jsonPath := filepath.Join(tmpDir, "YourLibrary.json")
	jsonData := `{"tracks":[{"artist":"Tame Impala","album":"Currents","track":"The Less I Know The Better","uri":"spotify:track:123"}]}`
	if err := os.WriteFile(jsonPath, []byte(jsonData), 0644); err != nil {
		t.Fatal(err)
	}
	jsonRes, err := ParseImportFile(jsonPath)
	if err != nil {
		t.Fatalf("ParseImportFile YourLibrary.json failed: %v", err)
	}
	if jsonRes.PlaylistName != "Spotify Liked Songs" || len(jsonRes.Tracks) != 1 || jsonRes.Tracks[0].Title != "The Less I Know The Better" {
		t.Fatalf("unexpected YourLibrary.json result: %+v", jsonRes)
	}
}

func TestParseSpotifyEmbedHTMLWithJSONEscapes(t *testing.T) {
	htmlWithEntities := `<script id="__NEXT_DATA__" type="application/json">{
  "props": {
    "pageProps": {
      "state": {
        "data": {
          "entity": {
            "type": "playlist",
            "name": "Rock &amp; &quot;Roll&quot;",
            "trackList": [
              {"uri": "spotify:track:1", "title": "Song \"Quoted\"", "subtitle": "Band", "duration": 150000}
            ]
          }
        }
      }
    }
  }
}</script>`
	res, err := parseSpotifyEmbedHTML(htmlWithEntities, "playlist", "https://open.spotify.com/playlist/test")
	if err != nil {
		t.Fatalf("parseSpotifyEmbedHTML failed on escaped JSON: %v", err)
	}
	if len(res.Tracks) != 1 || res.Tracks[0].Title != `Song "Quoted"` {
		t.Fatalf("unexpected track title: %+v", res.Tracks)
	}
}

func TestCachedAudioPathAndPermanentErrors(t *testing.T) {
	p1 := cachedAudioPath("/tmp/cache", "ytsearch1:Daft Punk - Get Lucky")
	p2 := cachedAudioPath("/tmp/cache", "ytsearch1:Daft Punk - Get Lucky")
	p3 := cachedAudioPath("/tmp/cache", "ytsearch1:Daft Punk - Instant Crush")
	if p1 != p2 {
		t.Fatalf("expected deterministic cache path, got %q vs %q", p1, p2)
	}
	if p1 == p3 {
		t.Fatalf("expected distinct cache paths for distinct tracks")
	}
	if !isPermanentYtdlpError("ERROR: [youtube] xyz: Private video. Sign in if you've been granted access") {
		t.Error("expected private video to be classified as permanent error")
	}
	if isPermanentYtdlpError("ERROR: HTTP Error 503: Service Unavailable") {
		t.Error("did not expect 503 to be classified as permanent error")
	}
}

func TestParseAndSaveYouTubeCookies(t *testing.T) {
	tmpHome := t.TempDir()
	t.Setenv("USERPROFILE", tmpHome)
	t.Setenv("HOME", tmpHome)

	// 1. Copy as cURL (bash)
	curlBash := `curl 'https://music.youtube.com/browse' \
  -H 'accept: */*' \
  -b 'VISITOR_INFO1_LIVE=v1; SID=sid123; SAPISID=sapisid456; __Secure-3PSID=sec789'`
	count, savedPath, err := ParseAndSaveYouTubeCookies(curlBash)
	if err != nil {
		t.Fatalf("ParseAndSaveYouTubeCookies bash failed: %v", err)
	}
	if count != 4 {
		t.Fatalf("expected 4 cookies saved, got %d", count)
	}
	data, err := os.ReadFile(savedPath)
	if err != nil {
		t.Fatalf("ReadFile saved cookies failed: %v", err)
	}
	text := string(data)
	if !strings.Contains(text, "# Netscape HTTP Cookie File") || !strings.Contains(text, ".youtube.com\tTRUE\t/\tTRUE\t2147483647\tSAPISID\tsapisid456") {
		t.Fatalf("unexpected Netscape cookies.txt content:\n%s", text)
	}

	// 2. Copy as cURL (cmd) on Windows
	curlCmd := `curl ^"https://music.youtube.com/browse^" ^
  -H ^"cookie: SID=cmdsid; SAPISID=cmdsapi^"`
	count, _, err = ParseAndSaveYouTubeCookies(curlCmd)
	if err != nil {
		t.Fatalf("ParseAndSaveYouTubeCookies cmd failed: %v", err)
	}
	if count != 2 {
		t.Fatalf("expected 2 cookies from cmd curl, got %d", count)
	}

	// 3. Reject non-YouTube cookie string
	if _, _, err := ParseAndSaveYouTubeCookies("Cookie: foo=bar; baz=qux"); err == nil {
		t.Fatal("expected error for non-YouTube cookies")
	}
}

package player

import (
	"math"
	"testing"
)

func approx(a, b float64) bool {
	return math.Abs(a-b) < 1e-9
}

func TestVolumeClamping(t *testing.T) {
	p := Get()

	// Volume above 1.0 should clamp to 1.0
	p.SetVolume(2.0)
	if v := p.GetVolume(); v != 1.0 {
		t.Fatalf("SetVolume(2.0) clamped to %v, want 1.0", v)
	}

	// Volume below 0.0 should clamp to 0.0
	p.SetVolume(-1.0)
	if v := p.GetVolume(); v != 0.0 {
		t.Fatalf("SetVolume(-1.0) clamped to %v, want 0.0", v)
	}

	// Normal volume should be preserved
	p.SetVolume(0.5)
	if v := p.GetVolume(); v != 0.5 {
		t.Fatalf("SetVolume(0.5) should be 0.5, got %v", v)
	}
}

func TestVolumeUpDown(t *testing.T) {
	p := Get()
	p.SetVolume(0.7)

	p.VolumeUp()
	if v := p.GetVolume(); !approx(v, 0.75) {
		t.Fatalf("VolumeUp from 0.7 should be 0.75, got %v", v)
	}

	p.VolumeDown()
	p.VolumeDown()
	if v := p.GetVolume(); !approx(v, 0.65) {
		t.Fatalf("VolumeDown twice from 0.75 should be 0.65, got %v", v)
	}
}

func TestInitialStateStopped(t *testing.T) {
	p := Get()
	if p.GetState() != StateStopped {
		t.Fatalf("initial state should be Stopped, got %v", p.GetState())
	}
	if p.IsPlaying() {
		t.Fatal("IsPlaying should be false initially")
	}
	if p.IsPaused() {
		t.Fatal("IsPaused should be false initially")
	}
}

func TestSeekOnStoppedPlayerIsNoop(t *testing.T) {
	p := Get()
	// Seek should not panic on a stopped player
	p.Seek(10 * 1000000000)  // 10 seconds forward
	p.Seek(-10 * 1000000000) // 10 seconds backward
	if p.GetState() != StateStopped {
		t.Fatalf("state should remain Stopped after seek, got %v", p.GetState())
	}
}

func TestAudioAnalyzerSeparatesBassAndTreble(t *testing.T) {
	const sr = 44100.0
	const n = 2048

	makeTone := func(freq float64) [][2]float64 {
		samples := make([][2]float64, n)
		for i := range samples {
			v := 0.8 * math.Sin(2*math.Pi*freq*float64(i)/sr)
			samples[i] = [2]float64{v, v * 0.5}
		}
		return samples
	}

	bass := NewAudioAnalyzer()
	bass.AnalyzeSamples(makeTone(110), sr)
	bassSnap := bass.Snapshot(true)
	if !bassSnap.Active {
		t.Fatalf("expected active snapshot after feeding samples")
	}
	if bassSnap.LeftRMS <= bassSnap.RightRMS {
		t.Errorf("expected LeftRMS (%v) > RightRMS (%v) for asymmetric stereo input", bassSnap.LeftRMS, bassSnap.RightRMS)
	}

	lowAvg := (bassSnap.Bands[0] + bassSnap.Bands[1] + bassSnap.Bands[2] + bassSnap.Bands[3]) / 4
	highAvg := (bassSnap.Bands[18] + bassSnap.Bands[19] + bassSnap.Bands[20] + bassSnap.Bands[21]) / 4
	if lowAvg <= highAvg {
		t.Errorf("110Hz tone should energize low bands (%v) more than high bands (%v)", lowAvg, highAvg)
	}

	treble := NewAudioAnalyzer()
	treble.AnalyzeSamples(makeTone(6000), sr)
	trebleSnap := treble.Snapshot(true)
	tLowAvg := (trebleSnap.Bands[0] + trebleSnap.Bands[1] + trebleSnap.Bands[2] + trebleSnap.Bands[3]) / 4
	tHighAvg := (trebleSnap.Bands[16] + trebleSnap.Bands[17] + trebleSnap.Bands[18] + trebleSnap.Bands[19]) / 4
	if tHighAvg <= tLowAvg {
		t.Errorf("6kHz tone should energize high bands (%v) more than low bands (%v)", tHighAvg, tLowAvg)
	}

	// Stopped/paused snapshot should report inactive
	if pausedSnap := treble.Snapshot(false); pausedSnap.Active {
		t.Errorf("expected inactive snapshot when playing=false")
	}
}

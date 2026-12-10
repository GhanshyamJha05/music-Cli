package player

import (
	"math"
	"math/cmplx"
	"sync"
	"time"
)

const (
	// SpectrumBands is the number of logarithmically spaced frequency bands.
	SpectrumBands = 24
	fftSize       = 512
)

// AudioMetrics holds a thread-safe snapshot of real-time frequency bands and stereo VU levels.
type AudioMetrics struct {
	Bands     [SpectrumBands]float64
	LeftRMS   float64
	RightRMS  float64
	LeftPeak  float64
	RightPeak float64
	Active    bool
}

// AudioAnalyzer computes zero-allocation Hann-windowed FFT spectrum bands and stereo VU levels
// directly from PCM audio frames on the playback thread.
type AudioAnalyzer struct {
	mu      sync.Mutex
	ring    [fftSize]float64
	ringPos int
	filled  int
	since   int

	hann [fftSize]float64
	fft  [fftSize]complex128

	bands     [SpectrumBands]float64
	leftRMS   float64
	rightRMS  float64
	leftPeak  float64
	rightPeak float64
	lastFeed  time.Time
}

// NewAudioAnalyzer creates a pre-allocated FFT & VU analyzer.
func NewAudioAnalyzer() *AudioAnalyzer {
	a := &AudioAnalyzer{}
	for i := 0; i < fftSize; i++ {
		a.hann[i] = 0.5 * (1.0 - math.Cos(2.0*math.Pi*float64(i)/float64(fftSize-1)))
	}
	return a
}

// Reset clears accumulated spectrum and VU state (e.g. on stop).
func (a *AudioAnalyzer) Reset() {
	a.mu.Lock()
	a.ring = [fftSize]float64{}
	a.ringPos = 0
	a.filled = 0
	a.since = 0
	a.bands = [SpectrumBands]float64{}
	a.leftRMS = 0
	a.rightRMS = 0
	a.leftPeak = 0
	a.rightPeak = 0
	a.lastFeed = time.Time{}
	a.mu.Unlock()
}

// AnalyzeSamples processes a block of stereo PCM samples in [-1, 1].
// It runs without heap allocations and updates smoothed frequency bands and L/R VU levels.
func (a *AudioAnalyzer) AnalyzeSamples(samples [][2]float64, sampleRate float64) {
	if len(samples) == 0 {
		return
	}
	if sampleRate <= 0 {
		sampleRate = 44100
	}

	var sumSqL, sumSqR float64
	var peakL, peakR float64
	for i := range samples {
		l := samples[i][0]
		r := samples[i][1]
		al := math.Abs(l)
		ar := math.Abs(r)
		if al > peakL {
			peakL = al
		}
		if ar > peakR {
			peakR = ar
		}
		sumSqL += l * l
		sumSqR += r * r
	}
	n := float64(len(samples))
	rmsL := clampUnit(math.Sqrt(sumSqL/n) * 1.9)
	rmsR := clampUnit(math.Sqrt(sumSqR/n) * 1.9)
	peakL = clampUnit(peakL)
	peakR = clampUnit(peakR)

	a.mu.Lock()
	defer a.mu.Unlock()

	a.lastFeed = time.Now()
	a.leftRMS = smoothLevel(a.leftRMS, rmsL, 0.72, 0.28)
	a.rightRMS = smoothLevel(a.rightRMS, rmsR, 0.72, 0.28)
	a.leftPeak = smoothLevel(a.leftPeak, peakL, 0.90, 0.10)
	a.rightPeak = smoothLevel(a.rightPeak, peakR, 0.90, 0.10)

	for i := range samples {
		mono := 0.5 * (samples[i][0] + samples[i][1])
		a.ring[a.ringPos] = mono
		a.ringPos = (a.ringPos + 1) % fftSize
		if a.filled < fftSize {
			a.filled++
		}
		a.since++
		if a.filled == fftSize && a.since >= fftSize/2 {
			a.since = 0
			a.computeSpectrumLocked(sampleRate)
		}
	}
}

// Snapshot returns the current smoothed audio metrics.
func (a *AudioAnalyzer) Snapshot(playing bool) AudioMetrics {
	a.mu.Lock()
	defer a.mu.Unlock()

	if !playing || a.lastFeed.IsZero() || time.Since(a.lastFeed) > 750*time.Millisecond {
		return AudioMetrics{}
	}
	return AudioMetrics{
		Bands:     a.bands,
		LeftRMS:   a.leftRMS,
		RightRMS:  a.rightRMS,
		LeftPeak:  a.leftPeak,
		RightPeak: a.rightPeak,
		Active:    true,
	}
}

func (a *AudioAnalyzer) computeSpectrumLocked(sampleRate float64) {
	for i := 0; i < fftSize; i++ {
		idx := (a.ringPos + i) % fftSize
		a.fft[i] = complex(a.ring[idx]*a.hann[i], 0)
	}

	fft512(&a.fft)

	// Map positive frequency bins [1 .. fftSize/2] into SpectrumBands log-spaced buckets.
	nyquist := sampleRate / 2.0
	minFreq := 55.0
	maxFreq := math.Min(13500.0, nyquist*0.92)
	if maxFreq <= minFreq {
		maxFreq = nyquist
	}
	logMin := math.Log(minFreq)
	logSpan := math.Log(maxFreq) - logMin

	for b := 0; b < SpectrumBands; b++ {
		fLo := math.Exp(logMin + logSpan*float64(b)/float64(SpectrumBands))
		fHi := math.Exp(logMin + logSpan*float64(b+1)/float64(SpectrumBands))

		binLo := int(math.Floor(fLo * float64(fftSize) / sampleRate))
		binHi := int(math.Ceil(fHi * float64(fftSize) / sampleRate))
		if binLo < 1 {
			binLo = 1
		}
		if binHi < binLo {
			binHi = binLo
		}
		if binHi >= fftSize/2 {
			binHi = fftSize/2 - 1
		}

		var peakMag float64
		for k := binLo; k <= binHi; k++ {
			mag := cmplx.Abs(a.fft[k]) / float64(fftSize/4)
			if mag > peakMag {
				peakMag = mag
			}
		}

		// Gentle high-frequency tilt + log perceptual compression
		tilt := 1.0 + 0.55*(float64(b)/float64(SpectrumBands-1))
		scaled := math.Log1p(peakMag*tilt*14.0) / math.Log1p(14.0)
		target := clampUnit(scaled)

		a.bands[b] = smoothLevel(a.bands[b], target, 0.72, 0.24)
	}
}

func smoothLevel(prev, target, attack, decay float64) float64 {
	if target > prev {
		return prev + (target-prev)*attack
	}
	return prev + (target-prev)*decay
}

func clampUnit(v float64) float64 {
	if v < 0 {
		return 0
	}
	if v > 1 {
		return 1
	}
	return v
}

// fft512 computes an in-place iterative Cooley-Tukey radix-2 FFT for N = 512.
func fft512(buf *[fftSize]complex128) {
	// Bit-reversal permutation
	j := 0
	for i := 1; i < fftSize; i++ {
		bit := fftSize >> 1
		for ; j&bit != 0; bit >>= 1 {
			j ^= bit
		}
		j ^= bit
		if i < j {
			buf[i], buf[j] = buf[j], buf[i]
		}
	}

	// Butterfly stages
	for size := 2; size <= fftSize; size <<= 1 {
		half := size >> 1
		angle := -2.0 * math.Pi / float64(size)
		wStep := cmplx.Rect(1, angle)
		for start := 0; start < fftSize; start += size {
			w := complex(1, 0)
			for k := 0; k < half; k++ {
				u := buf[start+k]
				t := w * buf[start+k+half]
				buf[start+k] = u + t
				buf[start+k+half] = u - t
				w *= wStep
			}
		}
	}
}

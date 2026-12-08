package music

import (
	"math"
	"math/cmplx"
)

const (
	bandCount = 16
	lowestHz  = 50.0
	highestHz = 12000.0
	// Below this the output counts as silent, so noise is not amplified.
	quietest = 4.0
	decay    = 0.85
)

type meter struct {
	peak float64
	held [bandCount]float64
}

// levels returns each band's loudness from 0 to 1, relative to the recent peak
// so that the display does not depend on the volume setting.
func (m *meter) levels(window []float64) [bandCount]float64 {
	spectrum := make([]complex128, len(window))
	for i, sample := range window {
		hann := 0.5 - 0.5*math.Cos(2*math.Pi*float64(i)/float64(len(window)-1))
		spectrum[i] = complex(sample*hann, 0)
	}
	fft(spectrum)

	var bands [bandCount]float64
	loudest := 0.0
	for band := range bands {
		low, high := bandEdge(band, len(window)), bandEdge(band+1, len(window))
		for bin := low; bin < max(high, low+1); bin++ {
			bands[band] = max(bands[band], cmplx.Abs(spectrum[bin]))
		}
		loudest = max(loudest, bands[band])
	}
	m.peak = max(loudest, m.peak*0.995, quietest)
	for band := range bands {
		m.held[band] = max(math.Sqrt(bands[band]/m.peak), m.held[band]*decay)
	}
	return m.held
}

func bandEdge(band, size int) int {
	hz := lowestHz * math.Pow(highestHz/lowestHz, float64(band)/bandCount)
	return int(hz * float64(size) / sampleRate)
}

// fft is an in-place radix-2 transform; len(x) must be a power of two.
func fft(x []complex128) {
	for i, j := 1, 0; i < len(x); i++ {
		bit := len(x) >> 1
		for ; j&bit != 0; bit >>= 1 {
			j ^= bit
		}
		j ^= bit
		if i < j {
			x[i], x[j] = x[j], x[i]
		}
	}
	for size := 2; size <= len(x); size <<= 1 {
		step := cmplx.Rect(1, -2*math.Pi/float64(size))
		for start := 0; start < len(x); start += size {
			w := complex(1, 0)
			for i := start; i < start+size/2; i++ {
				even, odd := x[i], x[i+size/2]*w
				x[i], x[i+size/2] = even+odd, even-odd
				w *= step
			}
		}
	}
}

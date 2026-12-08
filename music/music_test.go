package music

import (
	"math"
	"testing"

	"reddragon/keyboard"
)

func TestToneLightsItsBandAndSilenceStaysDark(t *testing.T) {
	var silent meter
	for band, level := range silent.levels(make([]float64, windowSize)) {
		if level != 0 {
			t.Fatalf("silence lit band %d: %f", band, level)
		}
	}

	tone := make([]float64, windowSize)
	for i := range tone {
		tone[i] = 0.5 * math.Sin(2*math.Pi*100*float64(i)/sampleRate)
	}
	var m meter
	levels := m.levels(tone)
	if levels[2] < 0.9 || levels[12] > 0.1 {
		t.Fatalf("100 Hz gave %.2f", levels)
	}
}

func TestBarsGrowFromTheBottomRow(t *testing.T) {
	var levels [bandCount]float64
	levels[0] = 1.0 / keyRows

	frame := render(levels, Style{Color: keyboard.RGB{R: 200}})

	for _, key := range keyboard.Keys {
		lit := frame[key.Matrix] != keyboard.RGB{}
		if key.Name == "LCtrl" && !lit {
			t.Error("bottom-left key is dark")
		}
		if key.Name == "Esc" && lit {
			t.Error("top-left key is lit by a low level")
		}
	}
}

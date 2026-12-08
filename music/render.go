package music

import (
	"math"

	"reddragon/keyboard"
)

type Style struct {
	Rainbow bool
	Color   keyboard.RGB
}

const (
	keyRows   = 6.0
	rowHeight = 33.0
	firstRowY = 28
	leftX     = 20
	rightX    = 610
)

// render draws the bands as bars: low frequencies on the left, louder is taller.
func render(levels [bandCount]float64, style Style) [keyboard.FrameSize]keyboard.RGB {
	var frame [keyboard.FrameSize]keyboard.RGB
	for _, key := range keyboard.Keys {
		across := float64(key.X+key.W/2-leftX) / float64(rightX-leftX)
		band := min(int(across*bandCount), bandCount-1)
		fromBottom := keyRows - 1 - math.Round(float64(key.Y-firstRowY)/rowHeight)
		lit := min(max(levels[band]*keyRows-fromBottom, 0), 1)
		color := style.Color
		if style.Rainbow {
			color = hue(across * 0.8)
		}
		frame[key.Matrix] = dim(color, lit)
	}
	return frame
}

func hue(position float64) keyboard.RGB {
	channel := func(offset float64) byte {
		k := math.Mod(offset+position*6, 6)
		return byte(255 * (1 - max(0, min(k, 4-k, 1))))
	}
	return keyboard.RGB{R: channel(5), G: channel(3), B: channel(1)}
}

func dim(color keyboard.RGB, factor float64) keyboard.RGB {
	scale := func(v byte) byte { return byte(float64(v) * factor) }
	return keyboard.RGB{R: scale(color.R), G: scale(color.G), B: scale(color.B)}
}

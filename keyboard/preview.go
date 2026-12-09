package keyboard

import (
	"cmp"
	"math"
	"slices"
)

type spot struct {
	u, v  float64
	x, y  float64
	snake int
}

const (
	previewAspect = 167.0 / 590.0
	rowPitch      = 33.0
)

var spots = newSpots()

// PreviewFrame approximates what an effect looks like on the keyboard. The real
// animations live in the firmware and are not documented, so these are
// look-alikes. Keys that are dark are left out of the result.
func PreviewFrame(effect int, setting EffectSetting, seconds float64) map[string]RGB {
	frame := make(map[string]RGB, len(Keys))
	if effect <= 0 || effect >= len(Effects) || effect == SelfDefine {
		return frame
	}
	if !Effects[effect].Color {
		setting.Rainbow = true
	}
	p := seconds * 0.4 * float64(max(setting.Speed, 1))
	gain := float64(setting.Brightness) / 4
	for i, key := range Keys {
		level, hue := previewKey(effect, i, spots[i], p)
		if c := scale(tint(setting, hue), level*gain); c != (RGB{}) {
			frame[key.Name] = c
		}
	}
	return frame
}

func previewKey(effect, i int, s spot, p float64) (level, hue float64) {
	dx, dy := s.x-0.5, s.y-previewAspect/2
	dist := math.Hypot(dx, dy)
	turn := math.Atan2(dy, dx) / (2 * math.Pi)
	switch effect {
	case 1:
		return 1, s.u * 0.8
	case 2:
		return wave(p*0.5 - 0.25), math.Floor(p*0.5) * 0.2
	case 3:
		return 1, s.u + p*0.2
	case 4:
		behind := frac(p*0.5)*1.5 - 0.25 - s.u
		return trail(behind, 5), math.Floor(p*0.5) * 0.17
	case 5:
		column := noise(int(s.u*20), 0)
		return trail(frac(p*0.5+column)*1.6-0.3-s.v, 6), column
	case 6:
		return 1, turn + p*0.2
	case 7:
		cycle, age := cycleOf(p * 0.3)
		ox, oy := noise(cycle, 1), noise(cycle, 2)*previewAspect
		ring := math.Hypot(s.x-ox, s.y-oy) - age
		return math.Exp(-sq(ring/0.08)) * (1 - age), noise(cycle, 3)
	case 8:
		cycle, age := cycleOf(p*0.3 + noise(i, 0))
		if noise(i, cycle+7) > 0.3 {
			return 0, 0
		}
		return sq(math.Sin(math.Pi * age)), noise(i, cycle+99)
	case 9:
		return sq(wave(s.u*0.7 - p*0.25)), s.u * 0.8
	case 10:
		behind := frac(p*0.15)*float64(len(Keys)+14) - float64(s.snake)
		if behind < 0 || behind > 14 {
			return 0, 0
		}
		return 1 - behind/14, float64(s.snake) / float64(len(Keys))
	case 11:
		return 0.3 + 0.7*wave(s.u*2.5-p*0.4), s.u - p*0.2
	case 12:
		for j := range 4 {
			press := math.Floor(p*1.5) - float64(j)
			if int(noise(int(press), 5)*float64(len(Keys))) == i {
				level = max(level, math.Exp(-(p*1.5-press)*1.2))
			}
		}
		return level, s.u * 0.8
	case 13:
		centre := 0.5 + 0.38*math.Sin(2*math.Pi*(s.u*1.2-p*0.3))
		return math.Exp(-sq((s.v - centre) / 0.2)), s.u + p*0.1
	case 14:
		at := 1 - math.Abs(2*frac(p*0.2)-1)
		return math.Exp(-sq((s.u - at) / 0.07)), math.Floor(p*0.4) * 0.17
	case 15:
		return sq(0.5 + 0.5*math.Cos(2*math.Pi*3*(turn-p*0.15))), turn
	case 16:
		return 1, s.v*0.9 + s.u*0.3 - p*0.25
	case 17:
		return 0.4 + 0.6*wave(dist*4-p*0.5), dist*1.5 - p*0.2
	case 18:
		return sq(wave(turn*2 + dist*2.5 - p*0.4)), turn + p*0.1
	case 19:
		phase := frac(p * 0.3)
		level = max(math.Exp(-sq((s.u-phase*0.5)/0.05)), math.Exp(-sq((s.u-1+phase*0.5)/0.05)))
		if phase > 0.85 {
			level = max(level, (1-(phase-0.85)/0.15)*math.Exp(-sq((s.u-0.5)/0.35)))
		}
		return level, math.Floor(p*0.3) * 0.19
	case 20:
		return 0.6 + 0.4*wave(p*0.3+noise(i, 0)), s.u + p*0.1
	}
	return 0, 0
}

func tint(setting EffectSetting, hue float64) RGB {
	if setting.Rainbow {
		return hsv(hue)
	}
	return setting.Color
}

func hsv(hue float64) RGB {
	channel := func(offset float64) byte {
		k := math.Mod(offset+frac(hue)*6, 6)
		return byte(255 * (1 - max(0, min(k, 4-k, 1))))
	}
	return RGB{R: channel(5), G: channel(3), B: channel(1)}
}

func scale(c RGB, factor float64) RGB {
	factor = min(max(factor, 0), 1)
	part := func(v byte) byte { return byte(float64(v) * factor) }
	return RGB{R: part(c.R), G: part(c.G), B: part(c.B)}
}

func trail(behind, falloff float64) float64 {
	if behind < 0 {
		return 0
	}
	return math.Exp(-behind * falloff)
}

func cycleOf(x float64) (cycle int, age float64) {
	return int(math.Floor(x)), frac(x)
}

func wave(x float64) float64 {
	return 0.5 + 0.5*math.Sin(2*math.Pi*x)
}

func frac(x float64) float64 {
	return x - math.Floor(x)
}

func sq(x float64) float64 {
	return x * x
}

func noise(a, b int) float64 {
	h := uint32(a)*0x9E3779B1 ^ uint32(b)*0x85EBCA6B
	h ^= h >> 15
	h *= 0x2C1B3C6D
	h ^= h >> 12
	h *= 0x297A2D39
	h ^= h >> 15
	return float64(h) / (1 << 32)
}

func newSpots() []spot {
	const left, width, top, height = 20, 590, 43, 167
	out := make([]spot, len(Keys))
	rows := make([]int, len(Keys))
	for i, key := range Keys {
		cx, cy := float64(key.X+key.W/2), float64(key.Y+key.H/2)
		u, v := (cx-left)/width, (cy-top)/height
		out[i] = spot{u: u, v: v, x: u, y: v * previewAspect}
		rows[i] = int(math.Round(float64(key.Y-Keys[0].Y) / rowPitch))
	}
	order := make([]int, len(Keys))
	for i := range order {
		order[i] = i
	}
	along := func(i int) float64 {
		if rows[i]%2 == 1 {
			return -out[i].u
		}
		return out[i].u
	}
	slices.SortFunc(order, func(a, b int) int {
		return cmp.Or(cmp.Compare(rows[a], rows[b]), cmp.Compare(along(a), along(b)))
	})
	for rank, i := range order {
		out[i].snake = rank
	}
	return out
}

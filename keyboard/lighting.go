package keyboard

import (
	"bytes"
	"fmt"
)

type Effect struct {
	Code       int
	Name       string
	Speed      bool
	Color      bool
	Multicolor bool
}

type Light struct {
	Effect     int
	Color      int
	Speed      int
	Brightness int
}

// Bar is the separate light bar. Unless Custom is set it is left as the
// keyboard's own Fn shortcuts have it.
type Bar struct {
	Custom bool
	Mode   int
	Color  int
	Speed  int
}

const (
	MaxBarMode  = 4
	MaxBarColor = 6
	MaxBarSpeed = 2

	offsetBarMode  = 0x14
	offsetBarColor = 0x15
	offsetBarSpeed = 0x17

	Keep       = -1
	Multicolor = 7
	SelfDefine = 21

	offsetCustom  = 0x0C
	offsetEffect  = 0x0D
	offsetGroup   = 0x0E
	firstGroup    = 0x20
	offsetPairs   = 0x1C
	offsetTrailer = 0x46
)

var Effects = []Effect{
	{0, "Off", false, false, false},
	{1, "Fixed on", false, true, true},
	{2, "Respire", true, true, true},
	{3, "Rainbow", true, false, false},
	{4, "Flash away", true, true, true},
	{5, "Raindrops", true, true, true},
	{6, "Rainbow wheel", true, false, false},
	{7, "Ripples shining", true, true, true},
	{8, "Stars twinkle", true, true, true},
	{9, "Shadow disappear", true, true, true},
	{10, "Retro snake", true, true, true},
	{11, "Neon stream", true, true, true},
	{12, "Reaction", true, true, true},
	{13, "Sine wave", true, true, true},
	{14, "Retinue scanning", true, true, true},
	{15, "Rotating windmill", true, false, false},
	{16, "Colorful waterfall", true, false, false},
	{17, "Blossoming", true, false, false},
	{18, "Rotating storm", true, true, true},
	{19, "Collision", true, true, true},
	{20, "Perfect", true, true, true},
	{SelfDefine, "Self-define", false, false, false},
}

func ApplyLight(settings []byte, light Light) ([]byte, error) {
	if err := validate(light); err != nil {
		return nil, err
	}
	out := bytes.Clone(settings)
	out[offsetCustom] = 0
	out[offsetEffect] = byte(light.Effect)
	if light.Effect == SelfDefine {
		out[offsetCustom] = 1
		out[offsetGroup] = firstGroup
	}
	out[offsetPairs], out[offsetPairs+1] = 0xFF, 0xFF
	out[offsetTrailer], out[offsetTrailer+1] = 0x5A, 0xA5
	if light.Effect == 0 || light.Effect == SelfDefine || (light.Color == Keep && light.Speed == Keep && light.Brightness == Keep) {
		return out, nil
	}
	pair := out[offsetPairs+2*light.Effect:][:2]
	if pair[0] == 0xFF && pair[1] == 0xFF {
		pair[0], pair[1] = Multicolor, 0x44
	}
	if light.Color != Keep {
		pair[0] = pair[0]&0xF0 | byte(light.Color)
	}
	if light.Speed != Keep {
		pair[1] = byte(light.Speed)<<4 | pair[1]&0x0F
	}
	if light.Brightness != Keep {
		pair[1] = pair[1]&0xF0 | byte(light.Brightness)
	}
	return out, nil
}

func applyBar(settings []byte, bar Bar) ([]byte, error) {
	if !bar.Custom {
		return settings, nil
	}
	if bar.Mode < 0 || bar.Mode > MaxBarMode || bar.Color < 0 || bar.Color > MaxBarColor || bar.Speed < 0 || bar.Speed > MaxBarSpeed {
		return nil, fmt.Errorf("light bar setting out of range: %+v", bar)
	}
	out := bytes.Clone(settings)
	out[offsetBarMode] = byte(bar.Mode)
	out[offsetBarColor] = byte(bar.Color)
	out[offsetBarSpeed] = byte(bar.Speed)
	return out, nil
}

func validate(light Light) error {
	if light.Effect < 0 || light.Effect >= len(Effects) {
		return fmt.Errorf("effect must be 0..%d", len(Effects)-1)
	}
	effect := Effects[light.Effect]
	switch {
	case light.Color != Keep && !effect.Color:
		return fmt.Errorf("%s has no color setting", effect.Name)
	case light.Color != Keep && (light.Color < 0 || light.Color > Multicolor):
		return fmt.Errorf("color must be 0..%d", Multicolor)
	case light.Speed != Keep && !effect.Speed:
		return fmt.Errorf("%s has no speed setting", effect.Name)
	case light.Speed != Keep && (light.Speed < 1 || light.Speed > 4):
		return fmt.Errorf("speed must be 1..4")
	case light.Brightness != Keep && (effect.Code == 0 || effect.Code == SelfDefine):
		return fmt.Errorf("%s has no brightness setting", effect.Name)
	case light.Brightness != Keep && (light.Brightness < 0 || light.Brightness > 4):
		return fmt.Errorf("brightness must be 0..4")
	}
	return nil
}

package keyboard

import "testing"

func TestPreviewOffAndSelfDefineAreDark(t *testing.T) {
	setting := EffectSetting{Color: RGB{R: 255}, Speed: 4, Brightness: 4}
	for _, effect := range []int{0, SelfDefine, -1, len(Effects)} {
		if frame := PreviewFrame(effect, setting, 1); len(frame) != 0 {
			t.Errorf("effect %d lit %d keys", effect, len(frame))
		}
	}
}

func TestPreviewZeroBrightnessIsDark(t *testing.T) {
	setting := EffectSetting{Color: RGB{R: 255}, Rainbow: true, Speed: 4}
	for effect := 1; effect < SelfDefine; effect++ {
		if frame := PreviewFrame(effect, setting, 1); len(frame) != 0 {
			t.Errorf("%s lit %d keys at brightness 0", Effects[effect].Name, len(frame))
		}
	}
}

func TestPreviewFixedOnUsesColor(t *testing.T) {
	setting := EffectSetting{Color: RGB{G: 200}, Speed: 1, Brightness: 4}
	frame := PreviewFrame(1, setting, 0)
	if len(frame) != len(Keys) {
		t.Fatalf("lit %d of %d keys", len(frame), len(Keys))
	}
	for name, c := range frame {
		if c != setting.Color {
			t.Fatalf("%s = %+v, want %+v", name, c, setting.Color)
		}
	}
}

func TestPreviewEveryEffectLightsKeysAndMoves(t *testing.T) {
	setting := EffectSetting{Color: RGB{R: 255}, Speed: 4, Brightness: 4}
	for effect := 1; effect < SelfDefine; effect++ {
		lit, moved := false, false
		first := PreviewFrame(effect, setting, 0)
		for step := range 200 {
			frame := PreviewFrame(effect, setting, float64(step)*0.1)
			lit = lit || len(frame) > 0
			moved = moved || !sameFrame(first, frame)
		}
		if !lit {
			t.Errorf("%s never lights a key", Effects[effect].Name)
		}
		if !moved && effect != 1 {
			t.Errorf("%s does not change over time", Effects[effect].Name)
		}
	}
}

func TestPreviewSnakeRanksEveryKeyOnce(t *testing.T) {
	seen := make([]bool, len(Keys))
	for _, s := range spots {
		if seen[s.snake] {
			t.Fatalf("rank %d used twice", s.snake)
		}
		seen[s.snake] = true
	}
}

func sameFrame(a, b map[string]RGB) bool {
	if len(a) != len(b) {
		return false
	}
	for name, c := range a {
		if b[name] != c {
			return false
		}
	}
	return true
}

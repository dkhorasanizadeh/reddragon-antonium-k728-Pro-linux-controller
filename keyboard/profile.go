package keyboard

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
)

type RGB struct {
	R, G, B byte
}

type EffectSetting struct {
	Color      RGB
	Rainbow    bool
	Speed      int
	Brightness int
}

type Kind string

const (
	KindKey      Kind = "key"
	KindMedia    Kind = "media"
	KindMacro    Kind = "macro"
	KindDisabled Kind = "disabled"
)

type Binding struct {
	Kind      Kind
	Modifiers byte
	Key       string
	Media     uint16
	Macro     string
}

type Loop byte

const (
	LoopCount  Loop = 1
	LoopHold   Loop = 2
	LoopToggle Loop = 4
)

type MacroEvent struct {
	Key     string
	Release bool
	DelayMS int
}

type Macro struct {
	Name   string
	Loop   Loop
	Count  int
	Events []MacroEvent
}

type Profile struct {
	Effect    int
	Effects   map[int]EffectSetting
	KeyColors map[string]RGB
	Bindings  map[string]Binding
	Macros    []Macro
	Bar       Bar
}

func NewProfile() Profile {
	return Profile{
		Effect:    1,
		Effects:   map[int]EffectSetting{},
		KeyColors: map[string]RGB{},
		Bindings:  map[string]Binding{},
	}
}

// ProfileFromSettings starts a profile from the lighting the keyboard holds now.
func ProfileFromSettings(settings []byte) Profile {
	profile := NewProfile()
	if effect := int(settings[offsetEffect]); effect < len(Effects) {
		profile.Effect = effect
	}
	profile.Bar = Bar{
		Mode:  min(int(settings[offsetBarMode]), MaxBarMode),
		Color: min(int(settings[offsetBarColor]), MaxBarColor),
		Speed: min(int(settings[offsetBarSpeed]), MaxBarSpeed),
	}
	for effect := 1; effect < SelfDefine; effect++ {
		pair := settings[offsetPairs+2*effect:][:2]
		if pair[0] == 0xFF && pair[1] == 0xFF {
			continue
		}
		setting := profile.Setting(effect)
		setting.Rainbow = pair[0]&0x0F == Multicolor
		setting.Speed = min(max(int(pair[1]>>4), 1), 4)
		setting.Brightness = min(int(pair[1]&0x0F), 4)
		profile.Effects[effect] = setting
	}
	return profile
}

func (p Profile) Setting(effect int) EffectSetting {
	if setting, ok := p.Effects[effect]; ok {
		return setting
	}
	return EffectSetting{Color: RGB{R: 255}, Rainbow: true, Speed: 4, Brightness: 4}
}

// LoadProfile returns fs.ErrNotExist when nothing has been saved yet.
func LoadProfile() (Profile, error) {
	profile := NewProfile()
	dir, err := ConfigDir()
	if err != nil {
		return profile, err
	}
	data, err := os.ReadFile(filepath.Join(dir, "profile.json"))
	if err != nil {
		return profile, err
	}
	return profile, json.Unmarshal(data, &profile)
}

func SaveProfile(profile Profile) error {
	dir, err := ConfigDir()
	if err != nil {
		return err
	}
	data, err := json.MarshalIndent(profile, "", "  ")
	if err != nil {
		return err
	}
	return os.WriteFile(filepath.Join(dir, "profile.json"), data, 0o644)
}

func ConfigDir() (string, error) {
	base, err := os.UserConfigDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(base, "reddragon")
	if err := os.MkdirAll(dir, 0o755); err != nil && !errors.Is(err, fs.ErrExist) {
		return "", err
	}
	return dir, nil
}

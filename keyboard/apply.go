package keyboard

import (
	"bytes"
	"fmt"
	"slices"
)

const (
	ledsPerChannel = 126
	colorGroups    = 5
	paletteRows    = 21
	paletteSlots   = 7
	macroSize      = 128
	macrosPerPage  = 8
	maxMacros      = 32
)

var defaultPalette = [paletteSlots]RGB{
	{255, 0, 0}, {255, 255, 0}, {0, 255, 0}, {0, 255, 255}, {0, 0, 255}, {255, 0, 255}, {255, 255, 255},
}

// Apply makes the keyboard match the profile. Keys without a binding go back to
// their factory action. Everything is encoded before the first write, so an
// invalid profile changes nothing.
func (d Device) Apply(profile Profile) error {
	settings, err := d.ReadSettings()
	if err != nil {
		return fmt.Errorf("read settings: %w", err)
	}
	keymap, err := d.ReadKeymap()
	if err != nil {
		return fmt.Errorf("read keymap: %w", err)
	}
	macros, slots, err := encodeMacros(profile)
	if err != nil {
		return err
	}
	nextKeymap, err := buildKeymap(keymap, profile, slots)
	if err != nil {
		return err
	}
	nextSettings, err := buildSettings(settings, profile)
	if err != nil {
		return err
	}

	if err := d.writePalette(paletteTable(profile)); err != nil {
		return fmt.Errorf("write colors: %w", err)
	}
	if profile.Effect == SelfDefine {
		if err := d.writeKeyColors(keyColorTable(profile)); err != nil {
			return fmt.Errorf("write per-key colors: %w", err)
		}
	}
	if err := d.writeMacros(macros); err != nil {
		return fmt.Errorf("write macros: %w", err)
	}
	if !bytes.Equal(keymap, nextKeymap) {
		if err := d.WriteKeymap(nextKeymap); err != nil {
			return fmt.Errorf("write keymap: %w", err)
		}
	}
	if err := d.WriteSettings(nextSettings); err != nil {
		return fmt.Errorf("write settings: %w", err)
	}
	return nil
}

func encodeMacros(profile Profile) ([]byte, map[string]int, error) {
	var used []string
	for _, binding := range profile.Bindings {
		if binding.Kind == KindMacro && !slices.Contains(used, binding.Macro) {
			used = append(used, binding.Macro)
		}
	}
	slices.Sort(used)
	if len(used) > maxMacros {
		return nil, nil, fmt.Errorf("at most %d macros can be assigned", maxMacros)
	}
	var data []byte
	slots := map[string]int{}
	for slot, name := range used {
		macro, ok := findMacro(profile, name)
		if !ok {
			return nil, nil, fmt.Errorf("no macro named %q", name)
		}
		encoded, err := encodeMacro(macro)
		if err != nil {
			return nil, nil, fmt.Errorf("macro %q: %w", name, err)
		}
		data = append(data, encoded...)
		slots[name] = slot
	}
	return data, slots, nil
}

func findMacro(profile Profile, name string) (Macro, bool) {
	for _, macro := range profile.Macros {
		if macro.Name == name {
			return macro, true
		}
	}
	return Macro{}, false
}

func encodeMacro(macro Macro) ([]byte, error) {
	if macro.Count < 1 || macro.Count > 0xFFFF {
		return nil, fmt.Errorf("repeat count must be 1..65535")
	}
	if macro.Loop != LoopCount && macro.Loop != LoopHold && macro.Loop != LoopToggle {
		return nil, fmt.Errorf("unknown loop mode %d", macro.Loop)
	}
	if len(macro.Events) == 0 {
		return nil, fmt.Errorf("has no events")
	}
	out := []byte{byte(macro.Count >> 8), byte(macro.Count)}
	held := map[byte]bool{}
	for _, event := range macro.Events {
		usage, ok := UsageOf(event.Key)
		if !ok {
			return nil, fmt.Errorf("unknown key %q", event.Key)
		}
		if event.DelayMS < 0 || event.DelayMS > 600_000 {
			return nil, fmt.Errorf("delay must be 0..600000 ms")
		}
		flag := byte(0)
		if event.Release {
			flag = 0x80
		}
		held[usage] = !event.Release
		delay := max(event.DelayMS, 3)
		if delay <= 127 {
			out = append(out, flag|byte(delay), usage)
			continue
		}
		hundreds := delay / 100
		out = append(out, flag|byte(max(delay%100, 3)), usage, 0, 3, byte(hundreds>>8), byte(hundreds))
	}
	for usage, down := range held {
		if down {
			return nil, fmt.Errorf("key with usage %02x is pressed but never released", usage)
		}
	}
	if len(out) > macroSize-2 {
		return nil, fmt.Errorf("too long: %d bytes, limit %d", len(out), macroSize-2)
	}
	return append(out, make([]byte, macroSize-len(out))...), nil
}

func buildKeymap(current []byte, profile Profile, slots map[string]int) ([]byte, error) {
	out := bytes.Clone(current)
	for _, key := range Keys {
		binding, bound := profile.Bindings[key.Name]
		if key.Name == "FN" {
			if bound {
				return nil, fmt.Errorf("the FN key cannot be remapped")
			}
			continue
		}
		action := FactoryAction(key)
		if bound {
			var err error
			if action, err = encodeBinding(profile, binding, slots); err != nil {
				return nil, fmt.Errorf("%s: %w", key.Name, err)
			}
		}
		setAction(out, key, action)
	}
	return out, nil
}

func encodeBinding(profile Profile, binding Binding, slots map[string]int) (Action, error) {
	switch binding.Kind {
	case KindDisabled:
		return Action{}, nil
	case KindMedia:
		return Action{0x04, 0, byte(binding.Media >> 8), byte(binding.Media)}, nil
	case KindMacro:
		macro, _ := findMacro(profile, binding.Macro)
		return Action{0x10, 0, byte(macro.Loop), byte(slots[binding.Macro])}, nil
	case KindKey:
		usage, ok := UsageOf(binding.Key)
		if !ok || usage >= firstMouseUsage {
			return Action{}, fmt.Errorf("cannot map to %q", binding.Key)
		}
		if usage >= firstModifierUsage && binding.Modifiers == 0 {
			return Action{entryMod, 0, 0, usage}, nil
		}
		return Action{0, 0, binding.Modifiers, usage}, nil
	}
	return Action{}, fmt.Errorf("unknown binding %q", binding.Kind)
}

func buildSettings(current []byte, profile Profile) ([]byte, error) {
	out := current
	for code, setting := range profile.Effects {
		if code < 1 || code >= SelfDefine {
			continue
		}
		var err error
		if out, err = ApplyLight(out, lightFor(code, setting)); err != nil {
			return nil, err
		}
	}
	out, err := ApplyLight(out, lightFor(profile.Effect, profile.Setting(profile.Effect)))
	if err != nil {
		return nil, err
	}
	return applyBar(out, profile.Bar)
}

func lightFor(code int, setting EffectSetting) Light {
	light := Light{Effect: code, Color: Keep, Speed: Keep, Brightness: Keep}
	if code <= 0 || code >= SelfDefine {
		return light
	}
	light.Brightness = setting.Brightness
	if Effects[code].Speed {
		light.Speed = setting.Speed
	}
	if Effects[code].Color {
		light.Color = 0
		if setting.Rainbow {
			light.Color = Multicolor
		}
	}
	return light
}

// The first row of the table is blank: effect n reads row n.
func paletteTable(profile Profile) []byte {
	table := make([]byte, paletteSlots*3)
	for effect := 1; effect <= paletteRows; effect++ {
		colors := defaultPalette
		colors[0] = profile.Setting(effect).Color
		for _, color := range colors {
			table = append(table, color.R, color.G, color.B)
		}
	}
	return table
}

// The keyboard has five per-key presets that cannot be read back; all get the
// same colors so switching preset on the keyboard never shows a blank one.
func keyColorTable(profile Profile) []byte {
	table := make([]byte, colorGroups*3*ledsPerChannel)
	for group := range colorGroups {
		for _, key := range Keys {
			color := profile.KeyColors[key.Name]
			for channel, value := range []byte{color.R, color.G, color.B} {
				table[(group*3+channel)*ledsPerChannel+key.LED] = value
			}
		}
	}
	return table
}

package keyboard

import "slices"

const (
	fnTable      = 0x210
	fnTableSlots = 48
	entryPointer = 0x02
	entryMod     = 0x06

	firstModifierUsage = 0xE0
	firstMouseUsage    = 0xF0
)

type Action [4]byte

var MouseButtons = []string{"MouseLeft", "MouseRight", "MouseMiddle"}

// ActionOf resolves what a key does without Fn. Keys that also have an Fn
// function hold a pointer entry instead of the action itself.
func ActionOf(keymap []byte, key Key) Action {
	offset := actionOffset(keymap, key)
	return Action(keymap[offset : offset+4])
}

func setAction(keymap []byte, key Key, action Action) {
	copy(keymap[actionOffset(keymap, key):], action[:])
}

func actionOffset(keymap []byte, key Key) int {
	offset := key.Matrix * 4
	if keymap[offset] == entryPointer {
		return fnTable + int(keymap[offset+3])%fnTableSlots*4
	}
	return offset
}

func FactoryAction(key Key) Action {
	if key.Name == "FN" {
		return Action{0x20, 0, 0, 0}
	}
	if key.Modifier != 0 {
		return Action{entryMod, 0, 0, key.usage()}
	}
	return Action{0, 0, 0, key.Usage}
}

func UsageOf(name string) (byte, bool) {
	if button := slices.Index(MouseButtons, name); button >= 0 {
		return firstMouseUsage + byte(button), true
	}
	for _, key := range Keys {
		if key.Name == name && key.Name != "FN" {
			return key.usage(), true
		}
	}
	return 0, false
}

func (k Key) usage() byte {
	if k.Modifier == 0 {
		return k.Usage
	}
	usage := byte(firstModifierUsage)
	for bit := k.Modifier; bit > 1; bit >>= 1 {
		usage++
	}
	return usage
}

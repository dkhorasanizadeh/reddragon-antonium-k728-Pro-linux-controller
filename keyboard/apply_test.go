package keyboard

import (
	"bytes"
	"os"
	"testing"
)

func factoryFlash(t *testing.T) flash {
	t.Helper()
	f := newFlash()
	for page, file := range map[byte]string{pageSettings: "testdata/factory-settings.bin", pageKeymap: "testdata/factory-keymap.bin"} {
		data, err := os.ReadFile(file)
		if err != nil {
			t.Fatal(err)
		}
		f.pages[page] = data
	}
	f.pages[pagePalette] = make([]byte, pageDataSize)
	f.pages[pageMacros] = make([]byte, pageDataSize)
	f.pages[pageKeyColors] = make([]byte, pageDataSize)
	f.pages[pageKeyColors+pageStep] = make([]byte, pageDataSize)
	return f
}

func TestApplyWritesAllPagesInVendorOrder(t *testing.T) {
	f := factoryFlash(t)
	profile := NewProfile()
	profile.Effect = SelfDefine
	profile.KeyColors["Esc"] = RGB{1, 2, 3}
	profile.Bindings["CapsLock"] = Binding{Kind: KindKey, Key: "Esc"}
	profile.Bindings["A"] = Binding{Kind: KindMacro, Macro: "hi"}
	profile.Macros = []Macro{{Name: "hi", Loop: LoopCount, Count: 1, Events: []MacroEvent{
		{Key: "H", DelayMS: 10},
		{Key: "H", Release: true, DelayMS: 250},
	}}}

	if err := (Device{f}).Apply(profile); err != nil {
		t.Fatal(err)
	}

	want := [][]byte{
		{6, 0x08, 0xB8, 0, 0x40, 0, 0, 0},
		{6, 0x09, 0xBC, 0, 0x40, 0, 0, 0},
		{6, 0x09, 0xC0, 0, 0x40, 0, 0, 0},
		{6, 0x05, 0xDC, 0, 0x40, 0, 0, 0},
		{6, 0x04, 0xD4, 0, 0x40, 0, 0, 0},
		{6, 0x03, 0xB6, 0, 0, 0, 0, 0},
	}
	if len(*f.writes) != len(want) {
		t.Fatalf("writes % x", *f.writes)
	}
	for i, header := range want {
		if !bytes.Equal((*f.writes)[i], header) {
			t.Errorf("write %d: % x, want % x", i, (*f.writes)[i], header)
		}
	}
	macro := []byte{0, 1, 10, 0x0B, 0x80 | 50, 0x0B, 0, 3, 0, 2}
	if got := f.pages[pageMacros][:len(macro)]; !bytes.Equal(got, macro) {
		t.Errorf("macro % x, want % x", got, macro)
	}
	keymap := f.pages[pageKeymap]
	if got := ActionOf(keymap, keyNamed(t, "CapsLock")); got != (Action{0, 0, 0, 0x29}) {
		t.Errorf("CapsLock % x", got)
	}
	if got := ActionOf(keymap, keyNamed(t, "A")); got != (Action{0x10, 0, 1, 0}) {
		t.Errorf("A % x", got)
	}
	if keymap[keyNamed(t, "CapsLock").Matrix*4] != entryPointer {
		t.Error("CapsLock lost its pointer to the Fn table")
	}
	colors := f.pages[pageKeyColors]
	if colors[0] != 1 || colors[ledsPerChannel] != 2 || colors[2*ledsPerChannel] != 3 {
		t.Error("Esc color not stored per channel")
	}
}

func TestEffectColorSitsInItsOwnRow(t *testing.T) {
	profile := NewProfile()
	profile.Effects[1] = EffectSetting{Color: RGB{156, 39, 176}}

	table := paletteTable(profile)

	if !bytes.Equal(table[:21], make([]byte, 21)) {
		t.Errorf("row 0 is not blank: % x", table[:21])
	}
	if !bytes.Equal(table[21:24], []byte{156, 39, 176}) {
		t.Errorf("effect 1 starts with % x", table[21:24])
	}
}

func TestLightBarIsOnlyTouchedWhenAsked(t *testing.T) {
	f := factoryFlash(t)
	settings := f.pages[pageSettings]
	settings[0x14], settings[0x15], settings[0x17] = 4, 5, 2
	profile := NewProfile()

	if err := (Device{f}).Apply(profile); err != nil {
		t.Fatal(err)
	}
	if got := []byte{settings[0x14], settings[0x15], settings[0x17]}; !bytes.Equal(got, []byte{4, 5, 2}) {
		t.Errorf("bar changed without being asked: % x", got)
	}

	profile.Bar = Bar{Custom: true, Mode: 1, Color: 3, Speed: 0}
	if err := (Device{f}).Apply(profile); err != nil {
		t.Fatal(err)
	}
	if got := []byte{settings[0x14], settings[0x15], settings[0x16], settings[0x17]}; !bytes.Equal(got, []byte{1, 3, 4, 0}) {
		t.Errorf("bar % x", got)
	}
}

func TestApplyDefaultProfileKeepsFactoryKeymap(t *testing.T) {
	f := factoryFlash(t)
	if err := (Device{f}).Apply(NewProfile()); err != nil {
		t.Fatal(err)
	}
	for _, header := range *f.writes {
		if header[2] == pageKeymap {
			t.Fatal("rewrote an unchanged keymap")
		}
	}
}

func TestApplyRejectsStuckKeyBeforeWriting(t *testing.T) {
	f := factoryFlash(t)
	profile := NewProfile()
	profile.Bindings["A"] = Binding{Kind: KindMacro, Macro: "stuck"}
	profile.Macros = []Macro{{Name: "stuck", Loop: LoopCount, Count: 1, Events: []MacroEvent{{Key: "H"}}}}

	if err := (Device{f}).Apply(profile); err == nil {
		t.Fatal("accepted a macro that never releases its key")
	}
	if len(*f.writes) != 0 {
		t.Fatal("wrote before validating")
	}
}

func keyNamed(t *testing.T, name string) Key {
	t.Helper()
	for _, key := range Keys {
		if key.Name == name {
			return key
		}
	}
	t.Fatalf("no key %s", name)
	return Key{}
}

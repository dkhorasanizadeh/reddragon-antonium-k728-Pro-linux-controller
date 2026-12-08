package keyboard

import (
	"bytes"
	"os"
	"testing"
)

type flash struct {
	identify []byte
	pages    map[byte][]byte
	request  *[]byte
	writes   *[][]byte
}

func (f flash) SetFeature(report []byte) error {
	if report[0] == reportCommand {
		*f.request = bytes.Clone(report)
		return nil
	}
	*f.writes = append(*f.writes, bytes.Clone(report[:pageHeaderSize]))
	copy(f.pages[report[2]], report[pageHeaderSize:])
	return nil
}

func (f flash) GetFeature(report []byte) (int, error) {
	if report[0] == reportCommand {
		return copy(report, f.identify), nil
	}
	cmd, page := (*f.request)[1], (*f.request)[2]
	copy(report, []byte{reportPage, cmd, page})
	copy(report[pageHeaderSize:], f.pages[page])
	return len(report), nil
}

func (f flash) Close() error { return nil }

func newFlash() flash {
	settings := make([]byte, settingsSize)
	settings[6], settings[7] = 0x5A, 0xA5
	return flash{
		identify: []byte{0x05, 0x01, 0x02, 0, 0, 0, 0x03, 0x39},
		pages:    map[byte][]byte{pageSettings: settings, pageKeymap: make([]byte, keymapSize)},
		request:  new([]byte),
		writes:   new([][]byte),
	}
}

func TestWriteSettingsHeader(t *testing.T) {
	f := newFlash()
	dev := Device{f}
	settings, err := dev.ReadSettings()
	if err != nil {
		t.Fatal(err)
	}
	next, err := ApplyLight(settings, Light{Effect: 1, Color: 0, Speed: Keep, Brightness: 4})
	if err != nil {
		t.Fatal(err)
	}
	if err := dev.WriteSettings(next); err != nil {
		t.Fatal(err)
	}
	want := []byte{0x06, 0x03, 0xB6, 0, 0, 0, 0, 0}
	if len(*f.writes) != 1 || !bytes.Equal((*f.writes)[0], want) {
		t.Fatalf("wrote % x, want % x", *f.writes, want)
	}
}

func TestRefusesToWriteAnotherModel(t *testing.T) {
	f := newFlash()
	f.identify = []byte{0x05, 0x01, 0x02, 0, 0, 0, 0x03, 0x38}

	if err := (Device{f}).WriteSettings(f.pages[pageSettings]); err == nil {
		t.Fatal("wrote to a keyboard with another signature")
	}
	if len(*f.writes) != 0 {
		t.Fatal("sent a write report anyway")
	}
}

func TestApplyLightChangesOnlyLighting(t *testing.T) {
	before, err := os.ReadFile("testdata/factory-settings.bin")
	if err != nil {
		t.Fatal(err)
	}
	after, err := ApplyLight(before, Light{Effect: 2, Color: 3, Speed: 1, Brightness: 2})
	if err != nil {
		t.Fatal(err)
	}
	var changed []int
	for i := range before {
		if before[i] != after[i] {
			changed = append(changed, i)
		}
	}
	want := []int{0x0C, 0x0D, 0x20, 0x21, 0x46, 0x47}
	if len(changed) != len(want) {
		t.Fatalf("changed offsets %x, want %x", changed, want)
	}
	for i := range want {
		if changed[i] != want[i] {
			t.Fatalf("changed offsets %x, want %x", changed, want)
		}
	}
	if after[0x20] != 0x03 || after[0x21] != 0x12 {
		t.Fatalf("pair % x", after[0x20:0x22])
	}
}

func TestFactoryKeymap(t *testing.T) {
	keymap, err := os.ReadFile("testdata/factory-keymap.bin")
	if err != nil {
		t.Fatal(err)
	}
	for _, key := range Keys {
		if got, want := ActionOf(keymap, key), FactoryAction(key); got != want {
			t.Errorf("%s: got % x, want % x", key.Name, got, want)
		}
	}
}

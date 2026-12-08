package keyboard

import (
	"bytes"
	"testing"
)

type fake struct {
	sent  *[][]byte
	reply []byte
}

func (f fake) SetFeature(report []byte) error {
	*f.sent = append(*f.sent, bytes.Clone(report))
	return nil
}

func (f fake) GetFeature(report []byte) (int, error) {
	return copy(report, f.reply), nil
}

func (f fake) Close() error { return nil }

func TestReadSettingsFraming(t *testing.T) {
	reply := make([]byte, pageReportSize)
	copy(reply, []byte{reportPage, cmdReadSettings, pageSettings})
	reply[pageHeaderSize+6] = 0x5A
	reply[pageHeaderSize+7] = 0xA5
	var sent [][]byte

	settings, err := Device{fake{&sent, reply}}.ReadSettings()
	if err != nil {
		t.Fatal(err)
	}
	if want := []byte{0x05, 0x83, 0xB6, 0, 0, 0}; len(sent) != 1 || !bytes.Equal(sent[0], want) {
		t.Fatalf("sent % x, want % x", sent, want)
	}
	if len(settings) != settingsSize || !HasMarker(settings) {
		t.Fatalf("bad settings: %d bytes", len(settings))
	}
}

func TestReadRejectsStaleReply(t *testing.T) {
	reply := make([]byte, pageReportSize)
	copy(reply, []byte{reportPage, cmdReadSettings, pageSettings})
	var sent [][]byte

	if _, err := (Device{fake{&sent, reply}}).ReadKeymap(); err == nil {
		t.Fatal("accepted a reply for a different page")
	}
}

func TestIdentifySignature(t *testing.T) {
	if !IsK728([]byte{0x05, 0x01, 0x02, 0, 0, 0, 0x03, 0x39}) {
		t.Fatal("rejected the expected signature")
	}
	if IsK728([]byte{0x05, 0x01, 0x02, 0, 0, 0}) {
		t.Fatal("accepted a short reply")
	}
}

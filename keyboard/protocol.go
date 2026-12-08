package keyboard

import (
	"bytes"
	"fmt"
	"slices"
	"time"
)

type Transport interface {
	SetFeature(report []byte) error
	GetFeature(report []byte) (int, error)
	Close() error
}

type Device struct {
	Transport
}

// Page addresses are specific to this model: the vendor program falls back to
// these because the K728 Pro config sets neither ProAddr nor StartMacro.
// Sibling boards use other addresses, and a wrong one can overwrite firmware.
const (
	pageSettings  = 0xB6
	pagePalette   = 0xB8
	pageKeyColors = 0xBC
	pageKeymap    = 0xD4
	pageMacros    = 0xDC
)

const (
	reportCommand = 0x05
	reportPage    = 0x06
	reportLive    = 0x08

	FrameSize = ledsPerChannel

	cmdIdentify     = 0x81
	cmdReadSettings = 0x83
	cmdReadKeymap   = 0x84
	cmdWriteSetting = 0x03
	cmdWriteKeymap  = 0x04
	cmdWriteMacro   = 0x05
	cmdWritePalette = 0x08
	cmdWriteColors  = 0x09

	pageDataSize = 1024
	pageStep     = 4

	pageReportSize = 1032
	pageHeaderSize = 8
	settingsSize   = 136
	keymapSize     = 1024
	markerOffset   = 0x06
)

var signature = []byte{0x02, 0x00, 0x00, 0x00, 0x03, 0x39}

func (d Device) Identify() ([]byte, error) {
	if err := d.command(cmdIdentify, 0); err != nil {
		return nil, err
	}
	reply := make([]byte, 8)
	reply[0] = reportCommand
	n, err := d.GetFeature(reply)
	if err != nil {
		return nil, err
	}
	return reply[:n], nil
}

func IsK728(identifyReply []byte) bool {
	return len(identifyReply) >= 8 && identifyReply[1] == 1 && bytes.Equal(identifyReply[2:8], signature)
}

func HasMarker(settings []byte) bool {
	return len(settings) > markerOffset+1 && settings[markerOffset] == 0x5A && settings[markerOffset+1] == 0xA5
}

func (d Device) ReadSettings() ([]byte, error) {
	settings, err := d.readPage(cmdReadSettings, pageSettings, settingsSize)
	if err == nil && !HasMarker(settings) {
		err = fmt.Errorf("settings page lacks the 5a a5 marker")
	}
	return settings, err
}

func (d Device) ReadKeymap() ([]byte, error) {
	return d.readPage(cmdReadKeymap, pageKeymap, keymapSize)
}

// The write methods in this file are the only flash writes; none of them takes a
// page address from outside the package.
func (d Device) WriteSettings(settings []byte) error {
	if len(settings) != settingsSize || !HasMarker(settings) {
		return fmt.Errorf("refusing to write invalid settings (%d bytes)", len(settings))
	}
	return d.writePage([]byte{cmdWriteSetting, pageSettings, 0, 0, 0, 0, 0}, settings, d.ReadSettings)
}

func (d Device) WriteKeymap(keymap []byte) error {
	if len(keymap) != keymapSize {
		return fmt.Errorf("refusing to write a keymap of %d bytes", len(keymap))
	}
	return d.writePage([]byte{cmdWriteKeymap, pageKeymap, 0, 0x40, 0, 0, 0}, keymap, d.ReadKeymap)
}

func (d Device) writePalette(table []byte) error {
	return d.writeBlind(cmdWritePalette, pagePalette, table, 1)
}

func (d Device) writeKeyColors(table []byte) error {
	return d.writeBlind(cmdWriteColors, pageKeyColors, table, 2)
}

func (d Device) writeMacros(data []byte) error {
	return d.writeBlind(cmdWriteMacro, pageMacros, data, maxMacros/macrosPerPage)
}

// StartLive prepares for SendFrame and returns a function that brings the
// stored lighting back.
func (d Device) StartLive() (func() error, error) {
	if err := d.checkModel(); err != nil {
		return nil, err
	}
	settings, err := d.ReadSettings()
	if err != nil {
		return nil, fmt.Errorf("read settings: %w", err)
	}
	return func() error { return d.WriteSettings(settings) }, nil
}

// SendFrame lights the keys without storing anything. Colors are indexed by
// Key.Matrix.
func (d Device) SendFrame(colors [FrameSize]RGB) error {
	report := []byte{reportLive, 0x0A, 0x7A, 0x01}
	for _, color := range colors {
		report = append(report, color.R, color.G, color.B)
	}
	return d.SetFeature(report)
}

// These pages cannot be read back, so nothing verifies them.
func (d Device) writeBlind(cmd, firstPage byte, data []byte, maxPages int) error {
	if len(data) > maxPages*pageDataSize {
		return fmt.Errorf("%d bytes do not fit in %d pages", len(data), maxPages)
	}
	page := firstPage
	for chunk := range slices.Chunk(data, pageDataSize) {
		if err := d.writePage([]byte{cmd, page, 0, 0x40, 0, 0, 0}, chunk, nil); err != nil {
			return err
		}
		page += pageStep
	}
	return nil
}

func (d Device) writePage(header, data []byte, readBack func() ([]byte, error)) error {
	if err := d.checkModel(); err != nil {
		return err
	}
	report := make([]byte, pageReportSize)
	report[0] = reportPage
	copy(report[1:], header)
	copy(report[pageHeaderSize:], data)
	if err := d.SetFeature(report); err != nil {
		return err
	}
	time.Sleep(60 * time.Millisecond)
	if readBack == nil {
		return nil
	}
	got, err := readBack()
	if err != nil {
		return fmt.Errorf("read back: %w", err)
	}
	if !bytes.Equal(got, data) {
		return fmt.Errorf("read back differs from what was written")
	}
	return nil
}

func (d Device) checkModel() error {
	id, err := d.Identify()
	if err != nil {
		return fmt.Errorf("identify: %w", err)
	}
	if !IsK728(id) {
		return fmt.Errorf("refusing to write: not a K728 Pro (identify reply % x)", id)
	}
	return nil
}

func (d Device) readPage(cmd, page byte, size int) ([]byte, error) {
	if err := d.command(cmd, page); err != nil {
		return nil, err
	}
	reply := make([]byte, pageReportSize)
	reply[0] = reportPage
	n, err := d.GetFeature(reply)
	if err != nil {
		return nil, err
	}
	if n < pageHeaderSize+size || reply[1] != cmd || reply[2] != page {
		return nil, fmt.Errorf("unexpected reply to %02x %02x: %d bytes, starting % x", cmd, page, n, reply[:pageHeaderSize])
	}
	return reply[pageHeaderSize : pageHeaderSize+size], nil
}

func (d Device) command(cmd, page byte) error {
	// The firmware silently ignores this report unless it is exactly 6 bytes.
	if err := d.SetFeature([]byte{reportCommand, cmd, page, 0, 0, 0}); err != nil {
		return err
	}
	time.Sleep(25 * time.Millisecond)
	return nil
}

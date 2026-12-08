// Package music turns what the computer is playing into live key colors.
package music

import (
	"context"
	"encoding/binary"
	"errors"
	"fmt"
	"io"
	"os/exec"
	"syscall"

	"reddragon/keyboard"
)

const (
	sampleRate = 44100
	windowSize = 2048
	hopSize    = sampleRate / 30
)

// Run lights the keys to the default audio output until ctx is cancelled, then
// brings the stored lighting back.
func Run(ctx context.Context, dev keyboard.Device, style Style) (err error) {
	restore, err := dev.StartLive()
	if err != nil {
		return err
	}
	capture := exec.CommandContext(ctx, "pw-record", "--raw", "--format=s16", "--channels=1",
		fmt.Sprintf("--rate=%d", sampleRate), "--latency=20ms", "-P", "{ stream.capture.sink = true }", "-")
	// Its own process group keeps Ctrl-C from killing it before ctx is cancelled.
	capture.SysProcAttr = &syscall.SysProcAttr{Setpgid: true}
	audio, err := capture.StdoutPipe()
	if err != nil {
		return err
	}
	if err := capture.Start(); err != nil {
		return fmt.Errorf("start audio capture: %w", err)
	}
	defer func() {
		capture.Process.Kill()
		capture.Wait()
		err = errors.Join(err, restore())
	}()
	return stream(ctx, dev, audio, style)
}

func stream(ctx context.Context, dev keyboard.Device, audio io.Reader, style Style) error {
	window := make([]float64, windowSize)
	chunk := make([]byte, hopSize*2)
	var meter meter
	for {
		if _, err := io.ReadFull(audio, chunk); err != nil {
			if ctx.Err() != nil {
				return nil
			}
			return fmt.Errorf("audio capture stopped: %w", err)
		}
		copy(window, window[hopSize:])
		for i := range hopSize {
			sample := int16(binary.LittleEndian.Uint16(chunk[2*i:]))
			window[windowSize-hopSize+i] = float64(sample) / 32768
		}
		if err := dev.SendFrame(render(meter.levels(window), style)); err != nil {
			return err
		}
	}
}

package main

import (
	"context"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"

	"reddragon/keyboard"
	"reddragon/music"
)

type musicPanel struct {
	style  music.Style
	swatch *canvas.Rectangle
	toggle *widget.Button
	cancel context.CancelFunc
	done   chan struct{}
}

func (e *editor) newMusicPanel() fyne.CanvasObject {
	p := &e.music
	p.style = music.Style{Rainbow: true, Color: keyboard.RGB{R: 255}}
	p.swatch = newSwatch()
	setSwatch(p.swatch, p.style.Color)
	rainbow := widget.NewCheck("Multicolor", nil)
	rainbow.SetChecked(p.style.Rainbow)
	rainbow.OnChanged = func(on bool) {
		p.style.Rainbow = on
		e.restartMusic()
	}
	pick := widget.NewButton("Pick color", func() {
		e.pickColor(func(picked keyboard.RGB) {
			p.style.Color = picked
			setSwatch(p.swatch, picked)
			rainbow.SetChecked(false)
			e.restartMusic()
		})
	})
	p.toggle = widget.NewButton("Start", e.toggleMusic)
	return container.NewVBox(
		widget.NewLabel("Lights the keys to whatever the computer is playing, while this app is open."),
		container.NewHBox(p.swatch, pick, rainbow),
		container.NewHBox(p.toggle),
	)
}

func (e *editor) toggleMusic() {
	if e.music.cancel != nil {
		e.stopMusic()
		return
	}
	e.startMusic()
}

func (e *editor) restartMusic() {
	if e.music.cancel != nil {
		e.stopMusic()
		e.startMusic()
	}
}

func (e *editor) startMusic() {
	p := &e.music
	ctx, cancel := context.WithCancel(context.Background())
	done := make(chan struct{})
	style := p.style
	p.cancel, p.done = cancel, done
	p.toggle.SetText("Stop")
	go func() {
		err := withDevice(func(dev keyboard.Device) error { return music.Run(ctx, dev, style) })
		// Closed before fyne.Do so that stopMusic can wait on the UI thread.
		close(done)
		if err == nil {
			return
		}
		fyne.Do(func() {
			if p.done == done {
				e.stopMusic()
				dialog.ShowError(err, e.window)
			}
		})
	}()
}

func (e *editor) stopMusic() {
	p := &e.music
	if p.cancel == nil {
		return
	}
	p.cancel()
	<-p.done
	p.cancel, p.done = nil, nil
	p.toggle.SetText("Start")
}

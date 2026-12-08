package main

import (
	"image/color"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"reddragon/keyboard"
)

type board struct {
	object fyne.CanvasObject
	caps   map[string]*keycap
}

type keycap struct {
	widget.BaseWidget
	face  *canvas.Rectangle
	label *canvas.Text
	tap   func()
}

const (
	boardScale = 1.5
	boardLeft  = 20
	boardTop   = 28
)

var (
	capIdle     = color.NRGBA{R: 55, G: 55, B: 62, A: 255}
	capChanged  = color.NRGBA{R: 40, G: 90, B: 170, A: 255}
	capSelected = color.NRGBA{R: 255, G: 255, B: 255, A: 255}
)

func newBoard(tap func(string)) board {
	b := board{caps: map[string]*keycap{}}
	keys := container.NewWithoutLayout()
	size := fyne.NewSize(0, 0)
	for _, key := range keyboard.Keys {
		cap := newKeycap(key.Name, func() { tap(key.Name) })
		position := fyne.NewPos(float32(key.X-boardLeft)*boardScale, float32(key.Y-boardTop)*boardScale)
		capSize := fyne.NewSize(float32(key.W)*boardScale, float32(key.H)*boardScale)
		cap.Move(position)
		cap.Resize(capSize)
		keys.Add(cap)
		b.caps[key.Name] = cap
		size = size.Max(fyne.NewSize(position.X+capSize.Width, position.Y+capSize.Height))
	}
	spacer := canvas.NewRectangle(color.Transparent)
	spacer.SetMinSize(size)
	b.object = container.NewPadded(container.NewCenter(container.NewStack(spacer, keys)))
	return b
}

func (b board) paint(e *editor) {
	for name, cap := range b.caps {
		fill := capIdle
		var border color.Color = color.Transparent
		switch e.tab {
		case tabLighting:
			setting := e.profile.Setting(e.profile.Effect)
			if e.profile.Effect == keyboard.SelfDefine {
				fill = capColor(e.profile.KeyColors[name])
			} else if keyboard.Effects[e.profile.Effect].Color && !setting.Rainbow {
				fill = capColor(setting.Color)
			}
		case tabColors:
			fill = capColor(e.profile.KeyColors[name])
		case tabKeys, tabMacros:
			if _, ok := e.profile.Bindings[name]; ok {
				fill = capChanged
			}
			if e.tab == tabKeys && name == e.keys.selected {
				border = capSelected
			}
		}
		cap.show(fill, border)
	}
}

func newKeycap(name string, tap func()) *keycap {
	cap := &keycap{face: canvas.NewRectangle(capIdle), label: canvas.NewText(name, color.White), tap: tap}
	cap.face.CornerRadius = 4
	cap.face.StrokeWidth = 2
	cap.label.TextSize = 11
	if len(name) > 6 {
		cap.label.TextSize = 9
	}
	cap.ExtendBaseWidget(cap)
	return cap
}

func capColor(c keyboard.RGB) color.NRGBA {
	if c == (keyboard.RGB{}) {
		return capIdle
	}
	return color.NRGBA{R: c.R, G: c.G, B: c.B, A: 255}
}

func (k *keycap) CreateRenderer() fyne.WidgetRenderer {
	return widget.NewSimpleRenderer(container.NewStack(k.face, container.NewCenter(k.label)))
}

func (k *keycap) Tapped(*fyne.PointEvent) {
	k.tap()
}

func (k *keycap) show(fill color.NRGBA, border color.Color) {
	k.face.FillColor = fill
	k.face.StrokeColor = border
	k.label.Color = color.White
	if int(fill.R)*3+int(fill.G)*6+int(fill.B) > 1400 {
		k.label.Color = color.Black
	}
	k.face.Refresh()
	k.label.Refresh()
}

package main

import (
	"image/color"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/canvas"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"

	"reddragon/keyboard"
)

type lightingPanel struct {
	effect     *widget.Select
	rainbow    *widget.Check
	color      *widget.Button
	swatch     *canvas.Rectangle
	brightness *widget.Slider
	speed      *widget.Slider
}

type colorsPanel struct {
	brush  keyboard.RGB
	swatch *canvas.Rectangle
}

func (e *editor) newLightingPanel() fyne.CanvasObject {
	var names []string
	for _, effect := range keyboard.Effects {
		names = append(names, effect.Name)
	}
	p := &e.lighting
	p.effect = widget.NewSelect(names, func(string) {
		if !e.syncing {
			e.profile.Effect = p.effect.SelectedIndex()
			e.refresh()
		}
	})
	p.rainbow = widget.NewCheck("Multicolor", func(on bool) {
		e.editEffect(func(s *keyboard.EffectSetting) { s.Rainbow = on })
	})
	p.swatch = newSwatch()
	p.color = widget.NewButton("Pick color", func() {
		e.pickColor(func(picked keyboard.RGB) {
			e.editEffect(func(s *keyboard.EffectSetting) { s.Color, s.Rainbow = picked, false })
		})
	})
	p.brightness = widget.NewSlider(0, 4)
	p.brightness.OnChanged = func(v float64) {
		e.editEffect(func(s *keyboard.EffectSetting) { s.Brightness = int(v) })
	}
	p.speed = widget.NewSlider(1, 4)
	p.speed.OnChanged = func(v float64) {
		e.editEffect(func(s *keyboard.EffectSetting) { s.Speed = int(v) })
	}
	form := widget.NewForm(
		widget.NewFormItem("Effect", p.effect),
		widget.NewFormItem("Color", container.NewHBox(p.swatch, p.color, p.rainbow)),
		widget.NewFormItem("Brightness", p.brightness),
		widget.NewFormItem("Speed", p.speed),
	)
	note := widget.NewLabel("The keyboard above previews the effect. It is an approximation: the real animation runs in the keyboard's firmware.")
	note.Wrapping = fyne.TextWrapWord
	return container.NewVBox(form, note)
}

func (e *editor) editEffect(change func(*keyboard.EffectSetting)) {
	if e.syncing {
		return
	}
	setting := e.profile.Setting(e.profile.Effect)
	change(&setting)
	e.profile.Effects[e.profile.Effect] = setting
	e.refresh()
}

func (e *editor) syncLighting() {
	p := &e.lighting
	effect := keyboard.Effects[e.profile.Effect]
	setting := e.profile.Setting(e.profile.Effect)
	p.effect.SetSelectedIndex(e.profile.Effect)
	p.rainbow.SetChecked(setting.Rainbow)
	p.brightness.SetValue(float64(setting.Brightness))
	p.speed.SetValue(float64(setting.Speed))
	setSwatch(p.swatch, setting.Color)
	enable(p.color, effect.Color)
	enable(p.rainbow, effect.Multicolor)
	enable(p.speed, effect.Speed)
	enable(p.brightness, effect.Code != 0 && effect.Code != keyboard.SelfDefine)
}

func (e *editor) newColorsPanel() fyne.CanvasObject {
	e.colors = colorsPanel{brush: keyboard.RGB{R: 255}, swatch: newSwatch()}
	setSwatch(e.colors.swatch, e.colors.brush)
	pick := widget.NewButton("Pick brush color", func() {
		e.pickColor(func(picked keyboard.RGB) {
			e.colors.brush = picked
			setSwatch(e.colors.swatch, picked)
		})
	})
	erase := widget.NewButton("Eraser", func() {
		e.colors.brush = keyboard.RGB{}
		setSwatch(e.colors.swatch, e.colors.brush)
	})
	fill := widget.NewButton("Fill all", func() {
		for _, key := range keyboard.Keys {
			e.paintKey(key.Name)
		}
	})
	return container.NewVBox(
		widget.NewLabel("Click keys above to paint them. Painting selects the Self-define effect."),
		container.NewHBox(e.colors.swatch, pick, erase, fill),
	)
}

func (e *editor) paintKey(key string) {
	e.profile.KeyColors[key] = e.colors.brush
	e.profile.Effect = keyboard.SelfDefine
	e.refresh()
}

func (e *editor) pickColor(done func(keyboard.RGB)) {
	picker := dialog.NewColorPicker("Color", "", func(c color.Color) {
		picked := color.NRGBAModel.Convert(c).(color.NRGBA)
		done(keyboard.RGB{R: picked.R, G: picked.G, B: picked.B})
	}, e.window)
	picker.Advanced = true
	picker.Show()
}

func newSwatch() *canvas.Rectangle {
	swatch := canvas.NewRectangle(color.Black)
	swatch.SetMinSize(fyne.NewSize(36, 36))
	swatch.CornerRadius = 4
	return swatch
}

func setSwatch(swatch *canvas.Rectangle, c keyboard.RGB) {
	swatch.FillColor = color.NRGBA{R: c.R, G: c.G, B: c.B, A: 255}
	swatch.Refresh()
}

func enable(widget fyne.Disableable, on bool) {
	if on {
		widget.Enable()
	} else {
		widget.Disable()
	}
}

func (e *editor) animate() {
	go func() {
		for range time.Tick(time.Second / 30) {
			fyne.Do(func() {
				if e.tab == tabLighting {
					e.board.paint(e)
				}
			})
		}
	}()
}

func (e *editor) previewFrame() map[string]keyboard.RGB {
	if e.profile.Effect == keyboard.SelfDefine {
		return e.profile.KeyColors
	}
	return keyboard.PreviewFrame(e.profile.Effect, e.profile.Setting(e.profile.Effect), time.Since(e.started).Seconds())
}

package main

import (
	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"reddragon/keyboard"
)

type barPanel struct {
	custom *widget.Check
	mode   *widget.Select
	color  *widget.Select
	speed  *widget.Select
}

// Each list is indexed by the value the keyboard stores.
var (
	barModes  = []string{"Off", "Multicolor wave", "Color change", "Solid", "Heartbeat"}
	barColors = []string{"Red", "Green", "Blue", "Yellow", "Purple", "Cyan", "White"}
	barSpeeds = []string{"Slow", "Medium", "Fast"}
)

func (e *editor) newBarPanel() fyne.CanvasObject {
	p := &e.bar
	p.custom = widget.NewCheck("Set the light bar from this app", func(on bool) {
		if !e.syncing {
			e.profile.Bar.Custom = on
		}
	})
	p.mode = e.newBarSelect(barModes, func(bar *keyboard.Bar, v int) { bar.Mode = v })
	p.color = e.newBarSelect(barColors, func(bar *keyboard.Bar, v int) { bar.Color = v })
	p.speed = e.newBarSelect(barSpeeds, func(bar *keyboard.Bar, v int) { bar.Speed = v })
	return container.NewVBox(p.custom, widget.NewForm(
		widget.NewFormItem("Mode", p.mode),
		widget.NewFormItem("Color", p.color),
		widget.NewFormItem("Speed", p.speed),
	))
}

func (e *editor) newBarSelect(options []string, set func(*keyboard.Bar, int)) *widget.Select {
	choice := widget.NewSelect(options, nil)
	choice.OnChanged = func(string) {
		if e.syncing {
			return
		}
		set(&e.profile.Bar, choice.SelectedIndex())
		e.profile.Bar.Custom = true
		e.refresh()
	}
	return choice
}

func (e *editor) syncBar() {
	bar := e.profile.Bar
	e.bar.custom.SetChecked(bar.Custom)
	e.bar.mode.SetSelectedIndex(bar.Mode)
	e.bar.color.SetSelectedIndex(bar.Color)
	e.bar.speed.SetSelectedIndex(bar.Speed)
}

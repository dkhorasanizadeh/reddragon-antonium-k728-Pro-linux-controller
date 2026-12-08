package main

import (
	"slices"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/widget"

	"reddragon/keyboard"
)

type keysPanel struct {
	selected  string
	title     *widget.Label
	action    *widget.Select
	modifiers *widget.CheckGroup
	key       *widget.Select
	media     *widget.Select
	macro     *widget.Select
	keyRow    fyne.CanvasObject
	mediaRow  fyne.CanvasObject
	macroRow  fyne.CanvasObject
}

type mediaAction struct {
	name  string
	usage uint16
}

const (
	actionDefault  = "Factory default"
	actionKey      = "Key or shortcut"
	actionMedia    = "Media / system"
	actionMacro    = "Macro"
	actionDisabled = "Disabled"
)

var modifierNames = []string{"Ctrl", "Shift", "Alt", "Win"}

var mediaActions = []mediaAction{
	{"Play / pause", 0x00CD},
	{"Next track", 0x00B5},
	{"Previous track", 0x00B6},
	{"Stop", 0x00B7},
	{"Mute", 0x00E2},
	{"Volume up", 0x00E9},
	{"Volume down", 0x00EA},
	{"Screen brightness up", 0x006F},
	{"Screen brightness down", 0x0070},
	{"Media player", 0x0183},
	{"Mail", 0x018A},
	{"Calculator", 0x0192},
	{"File manager", 0x0194},
	{"Browser home", 0x0223},
}

func (e *editor) newKeysPanel() fyne.CanvasObject {
	p := &e.keys
	changed := func(string) { e.saveBinding() }
	p.title = widget.NewLabel("")
	p.action = widget.NewSelect([]string{actionDefault, actionKey, actionMedia, actionMacro, actionDisabled}, changed)
	p.modifiers = widget.NewCheckGroup(modifierNames, func([]string) { e.saveBinding() })
	p.modifiers.Horizontal = true
	var keys []string
	for _, key := range keyboard.Keys {
		if key.Name != "FN" {
			keys = append(keys, key.Name)
		}
	}
	p.key = widget.NewSelect(keys, changed)
	var media []string
	for _, action := range mediaActions {
		media = append(media, action.name)
	}
	p.media = widget.NewSelect(media, changed)
	p.macro = widget.NewSelect(nil, changed)
	p.keyRow = container.NewHBox(p.modifiers, p.key)
	p.mediaRow = p.media
	p.macroRow = p.macro
	clear := widget.NewButton("Reset all keys", func() {
		clear(e.profile.Bindings)
		e.refresh()
	})
	return container.NewVBox(p.title, p.action, p.keyRow, p.mediaRow, p.macroRow, container.NewHBox(clear))
}

func (e *editor) selectKey(key string) {
	e.keys.selected = key
	e.refresh()
}

// A half-filled choice (say "Macro" with no macro picked yet) is not stored.
func (e *editor) saveBinding() {
	p := &e.keys
	if e.syncing || p.selected == "" {
		return
	}
	var binding keyboard.Binding
	switch p.action.Selected {
	case actionDefault:
		delete(e.profile.Bindings, p.selected)
	case actionDisabled:
		binding.Kind = keyboard.KindDisabled
	case actionKey:
		if p.key.Selected != "" {
			binding = keyboard.Binding{Kind: keyboard.KindKey, Key: p.key.Selected}
			for _, name := range p.modifiers.Selected {
				binding.Modifiers |= 1 << slices.Index(modifierNames, name)
			}
		}
	case actionMedia:
		if i := p.media.SelectedIndex(); i >= 0 {
			binding = keyboard.Binding{Kind: keyboard.KindMedia, Media: mediaActions[i].usage}
		}
	case actionMacro:
		if p.macro.Selected != "" {
			binding = keyboard.Binding{Kind: keyboard.KindMacro, Macro: p.macro.Selected}
		}
	}
	if binding.Kind != "" {
		e.profile.Bindings[p.selected] = binding
	}
	e.showRows(p.action.Selected)
	e.board.paint(e)
}

func (e *editor) syncKeys() {
	p := &e.keys
	var macros []string
	for _, macro := range e.profile.Macros {
		macros = append(macros, macro.Name)
	}
	p.macro.SetOptions(macros)
	editable := p.selected != "" && p.selected != "FN"
	enable(p.action, editable)
	switch {
	case p.selected == "":
		p.title.SetText("Click a key above to change what it does.")
	case p.selected == "FN":
		p.title.SetText("The FN key cannot be remapped.")
	default:
		p.title.SetText("Key: " + p.selected)
	}
	binding, bound := e.profile.Bindings[p.selected]
	action := actionDefault
	p.modifiers.SetSelected(nil)
	p.key.ClearSelected()
	p.media.ClearSelected()
	p.macro.ClearSelected()
	if bound {
		switch binding.Kind {
		case keyboard.KindDisabled:
			action = actionDisabled
		case keyboard.KindKey:
			action = actionKey
			var modifiers []string
			for i, name := range modifierNames {
				if binding.Modifiers&(1<<i) != 0 {
					modifiers = append(modifiers, name)
				}
			}
			p.modifiers.SetSelected(modifiers)
			p.key.SetSelected(binding.Key)
		case keyboard.KindMedia:
			action = actionMedia
			p.media.SetSelectedIndex(slices.IndexFunc(mediaActions, func(m mediaAction) bool { return m.usage == binding.Media }))
		case keyboard.KindMacro:
			action = actionMacro
			p.macro.SetSelected(binding.Macro)
		}
	}
	p.action.SetSelected(action)
	e.showRows(action)
}

func (e *editor) showRows(action string) {
	show(e.keys.keyRow, action == actionKey)
	show(e.keys.mediaRow, action == actionMedia)
	show(e.keys.macroRow, action == actionMacro)
}

func show(object fyne.CanvasObject, visible bool) {
	if visible {
		object.Show()
	} else {
		object.Hide()
	}
}

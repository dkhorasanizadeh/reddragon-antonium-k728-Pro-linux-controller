package main

import (
	"testing"

	"fyne.io/fyne/v2/test"

	"reddragon/keyboard"
)

func TestEditingThroughTheWindow(t *testing.T) {
	app := test.NewApp()
	defer app.Quit()
	e := newEditor(app.NewWindow("test"), keyboard.NewProfile())

	e.tabs.SelectIndex(1)
	e.tapKey("W")
	if e.profile.Effect != keyboard.SelfDefine || e.profile.KeyColors["W"] != (keyboard.RGB{R: 255}) {
		t.Errorf("painting: effect %d, W %v", e.profile.Effect, e.profile.KeyColors["W"])
	}

	e.tabs.SelectIndex(2)
	e.tapKey("CapsLock")
	e.keys.action.SetSelected(actionKey)
	e.keys.key.SetSelected("Esc")
	e.keys.modifiers.SetSelected([]string{"Shift"})
	want := keyboard.Binding{Kind: keyboard.KindKey, Key: "Esc", Modifiers: 2}
	if got := e.profile.Bindings["CapsLock"]; got != want {
		t.Errorf("binding %+v, want %+v", got, want)
	}
	e.tapKey("A")
	e.tapKey("CapsLock")
	if got := e.profile.Bindings["CapsLock"]; got != want || len(e.profile.Bindings) != 1 {
		t.Errorf("selecting keys changed bindings: %+v", e.profile.Bindings)
	}
	e.keys.action.SetSelected(actionDefault)
	if len(e.profile.Bindings) != 0 {
		t.Errorf("binding not removed: %+v", e.profile.Bindings)
	}

	e.tabs.SelectIndex(3)
	e.profile.Macros = []keyboard.Macro{{Name: "one", Loop: keyboard.LoopCount, Count: 1}}
	e.macros.selected = "one"
	e.refresh()
	e.macros.recording = true
	e.recordKey("H", false)
	e.stopRecording()
	events := e.profile.Macros[0].Events
	if len(events) != 2 || events[0].Release || !events[1].Release || events[1].Key != "H" {
		t.Errorf("recorded %+v", events)
	}
}

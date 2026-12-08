package main

import (
	"fmt"
	"slices"
	"strconv"
	"strings"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/driver/desktop"
	"fyne.io/fyne/v2/widget"

	"reddragon/keyboard"
)

type macrosPanel struct {
	selected  string
	shown     string
	list      *widget.Select
	loop      *widget.Select
	count     *widget.Entry
	events    *widget.Entry
	problem   *widget.Label
	record    *widget.Button
	recording bool
	last      time.Time
}

var loopModes = []struct {
	name string
	loop keyboard.Loop
}{
	{"Run a set number of times", keyboard.LoopCount},
	{"Repeat while the key is held", keyboard.LoopHold},
	{"Repeat until any key is pressed", keyboard.LoopToggle},
}

var recordedNames = map[fyne.KeyName]string{
	fyne.KeyEscape: "Esc", fyne.KeyReturn: "Enter", fyne.KeyBackspace: "Backspace",
	fyne.KeyPageUp: "PgUp", fyne.KeyPageDown: "PgDn", desktop.KeyMenu: "App",
	desktop.KeyShiftLeft: "LShift", desktop.KeyShiftRight: "RShift",
	desktop.KeyControlLeft: "LCtrl", desktop.KeyControlRight: "RCtrl",
	desktop.KeyAltLeft: "LAlt", desktop.KeyAltRight: "RAlt",
	desktop.KeySuperLeft: "LWin", desktop.KeySuperRight: "LWin",
	desktop.KeyPrintScreen: "PrtSc",
}

func (e *editor) newMacrosPanel() fyne.CanvasObject {
	p := &e.macros
	p.list = widget.NewSelect(nil, func(name string) {
		if !e.syncing {
			e.stopRecording()
			p.selected = name
			e.refresh()
		}
	})
	add := widget.NewButton("New", e.addMacro)
	remove := widget.NewButton("Delete", e.removeMacro)
	var loops []string
	for _, mode := range loopModes {
		loops = append(loops, mode.name)
	}
	p.loop = widget.NewSelect(loops, func(string) {
		e.editMacro(func(m *keyboard.Macro) { m.Loop = loopModes[p.loop.SelectedIndex()].loop })
	})
	p.count = widget.NewEntry()
	p.count.OnChanged = func(text string) {
		if n, err := strconv.Atoi(text); err == nil {
			e.editMacro(func(m *keyboard.Macro) { m.Count = n })
		}
	}
	p.events = widget.NewMultiLineEntry()
	p.events.SetPlaceHolder("One event per line: press H 20  (key, then delay in ms before the next event)")
	p.events.SetMinRowsVisible(7)
	p.events.OnChanged = func(text string) {
		events, err := parseEvents(text)
		if err != nil {
			p.problem.SetText(err.Error())
			return
		}
		p.problem.SetText("")
		e.editMacro(func(m *keyboard.Macro) { m.Events = events })
	}
	p.problem = widget.NewLabel("")
	p.record = widget.NewButton("Record", e.toggleRecording)
	top := container.NewVBox(
		container.NewBorder(nil, nil, nil, container.NewHBox(add, remove), p.list),
		container.NewGridWithColumns(3, p.loop, p.count, p.record),
	)
	return container.NewBorder(top, p.problem, nil, nil, p.events)
}

func (e *editor) addMacro() {
	name := widget.NewEntry()
	dialog.ShowForm("New macro", "Create", "Cancel", []*widget.FormItem{widget.NewFormItem("Name", name)}, func(ok bool) {
		taken := slices.ContainsFunc(e.profile.Macros, func(m keyboard.Macro) bool { return m.Name == name.Text })
		if !ok || name.Text == "" || taken {
			return
		}
		e.profile.Macros = append(e.profile.Macros, keyboard.Macro{Name: name.Text, Loop: keyboard.LoopCount, Count: 1})
		e.macros.selected = name.Text
		e.refresh()
	}, e.window)
}

func (e *editor) removeMacro() {
	e.stopRecording()
	name := e.macros.selected
	e.profile.Macros = slices.DeleteFunc(e.profile.Macros, func(m keyboard.Macro) bool { return m.Name == name })
	for key, binding := range e.profile.Bindings {
		if binding.Kind == keyboard.KindMacro && binding.Macro == name {
			delete(e.profile.Bindings, key)
		}
	}
	e.macros.selected = ""
	e.refresh()
}

func (e *editor) editMacro(change func(*keyboard.Macro)) {
	if e.syncing {
		return
	}
	for i := range e.profile.Macros {
		if e.profile.Macros[i].Name == e.macros.selected {
			change(&e.profile.Macros[i])
		}
	}
}

func (e *editor) toggleRecording() {
	if e.macros.recording {
		e.stopRecording()
		return
	}
	canvas, ok := e.window.Canvas().(desktop.Canvas)
	if !ok || e.macros.selected == "" {
		return
	}
	e.macros.recording = true
	e.macros.last = time.Time{}
	e.macros.events.SetText("")
	e.macros.record.SetText("Stop recording")
	e.window.Canvas().Unfocus()
	canvas.SetOnKeyDown(func(event *fyne.KeyEvent) { e.recordKey(event.Name, false) })
	canvas.SetOnKeyUp(func(event *fyne.KeyEvent) { e.recordKey(event.Name, true) })
}

func (e *editor) recordKey(pressed fyne.KeyName, release bool) {
	name, ok := recordedNames[pressed]
	if !ok {
		name = string(pressed)
	}
	if _, known := keyboard.UsageOf(name); !known {
		e.macros.problem.SetText(fmt.Sprintf("Key %q cannot be recorded.", pressed))
		return
	}
	events, err := parseEvents(e.macros.events.Text)
	if err != nil {
		return
	}
	now := time.Now()
	if len(events) > 0 && !e.macros.last.IsZero() {
		events[len(events)-1].DelayMS = int(now.Sub(e.macros.last).Milliseconds())
	}
	e.macros.last = now
	events = append(events, keyboard.MacroEvent{Key: name, Release: release, DelayMS: 10})
	e.macros.events.SetText(formatEvents(events))
}

func (e *editor) stopRecording() {
	if !e.macros.recording {
		return
	}
	e.macros.recording = false
	e.macros.record.SetText("Record")
	if canvas, ok := e.window.Canvas().(desktop.Canvas); ok {
		canvas.SetOnKeyDown(nil)
		canvas.SetOnKeyUp(nil)
	}
	events, err := parseEvents(e.macros.events.Text)
	if err != nil {
		return
	}
	held := map[string]bool{}
	for _, event := range events {
		held[event.Key] = !event.Release
	}
	for key, down := range held {
		if down {
			events = append(events, keyboard.MacroEvent{Key: key, Release: true, DelayMS: 10})
		}
	}
	e.macros.events.SetText(formatEvents(events))
}

// The text fields are only reloaded when another macro is shown, so that a
// refresh never rewrites what is being typed.
func (e *editor) syncMacros() {
	p := &e.macros
	var names []string
	var current keyboard.Macro
	for _, macro := range e.profile.Macros {
		names = append(names, macro.Name)
		if macro.Name == p.selected {
			current = macro
		}
	}
	p.list.SetOptions(names)
	selected := current.Name != ""
	enable(p.loop, selected)
	enable(p.count, selected)
	enable(p.events, selected)
	enable(p.record, selected)
	if p.shown == p.selected {
		return
	}
	p.shown = p.selected
	p.problem.SetText("")
	if !selected {
		p.list.ClearSelected()
		p.loop.ClearSelected()
		p.count.SetText("")
		p.events.SetText("")
		return
	}
	p.list.SetSelected(current.Name)
	p.loop.SetSelectedIndex(slices.IndexFunc(loopModes, func(m struct {
		name string
		loop keyboard.Loop
	}) bool {
		return m.loop == current.Loop
	}))
	p.count.SetText(strconv.Itoa(current.Count))
	p.events.SetText(formatEvents(current.Events))
}

func parseEvents(text string) ([]keyboard.MacroEvent, error) {
	var events []keyboard.MacroEvent
	for number, line := range strings.Split(text, "\n") {
		fields := strings.Fields(line)
		if len(fields) == 0 {
			continue
		}
		if len(fields) != 3 || (fields[0] != "press" && fields[0] != "release") {
			return nil, fmt.Errorf("line %d: expected press|release <key> <ms>", number+1)
		}
		if _, ok := keyboard.UsageOf(fields[1]); !ok {
			return nil, fmt.Errorf("line %d: unknown key %q", number+1, fields[1])
		}
		delay, err := strconv.Atoi(fields[2])
		if err != nil {
			return nil, fmt.Errorf("line %d: delay must be a number", number+1)
		}
		events = append(events, keyboard.MacroEvent{Key: fields[1], Release: fields[0] == "release", DelayMS: delay})
	}
	return events, nil
}

func formatEvents(events []keyboard.MacroEvent) string {
	var text strings.Builder
	for _, event := range events {
		verb := "press"
		if event.Release {
			verb = "release"
		}
		fmt.Fprintf(&text, "%s %s %d\n", verb, event.Key, event.DelayMS)
	}
	return text.String()
}

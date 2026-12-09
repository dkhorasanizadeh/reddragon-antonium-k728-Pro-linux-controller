package main

import (
	"errors"
	"fmt"
	"io/fs"
	"time"

	"fyne.io/fyne/v2"
	"fyne.io/fyne/v2/app"
	"fyne.io/fyne/v2/container"
	"fyne.io/fyne/v2/dialog"
	"fyne.io/fyne/v2/widget"

	"reddragon/keyboard"
)

type tab string

const (
	tabLighting tab = "Lighting"
	tabColors   tab = "Per-key colors"
	tabKeys     tab = "Keys"
	tabMacros   tab = "Macros"
	tabMusic    tab = "Music"
	tabBar      tab = "Light bar"
)

type editor struct {
	window   fyne.Window
	profile  keyboard.Profile
	tab      tab
	tabs     *container.AppTabs
	board    board
	status   *widget.Label
	lighting lightingPanel
	colors   colorsPanel
	keys     keysPanel
	macros   macrosPanel
	music    musicPanel
	bar      barPanel
	syncing  bool
	started  time.Time
}

func runGUI() error {
	profile, err := initialProfile()
	if err != nil {
		return err
	}
	application := app.NewWithID("io.github.reddragon")
	e := newEditor(application.NewWindow("Redragon K728 Pro"), profile)
	e.window.SetOnClosed(func() {
		e.stopMusic()
		if err := keyboard.SaveProfile(e.profile); err != nil {
			fmt.Println("could not save profile:", err)
		}
	})
	e.animate()
	e.window.ShowAndRun()
	return nil
}

func newEditor(window fyne.Window, profile keyboard.Profile) *editor {
	e := &editor{
		window:  window,
		profile: profile,
		tab:     tabLighting,
		started: time.Now(),
		status:  widget.NewLabel("Changes reach the keyboard when you press Apply."),
	}
	e.board = newBoard(e.tapKey)
	e.tabs = container.NewAppTabs(
		container.NewTabItem(string(tabLighting), e.newLightingPanel()),
		container.NewTabItem(string(tabColors), e.newColorsPanel()),
		container.NewTabItem(string(tabKeys), e.newKeysPanel()),
		container.NewTabItem(string(tabMacros), e.newMacrosPanel()),
		container.NewTabItem(string(tabMusic), e.newMusicPanel()),
		container.NewTabItem(string(tabBar), e.newBarPanel()),
	)
	e.tabs.OnSelected = func(item *container.TabItem) {
		e.stopRecording()
		e.tab = tab(item.Text)
		e.refresh()
	}
	apply := widget.NewButton("Apply to keyboard", e.apply)
	apply.Importance = widget.HighImportance
	footer := container.NewBorder(nil, nil, nil, apply, e.status)
	e.window.SetContent(container.NewBorder(e.board.object, footer, nil, nil, e.tabs))
	e.refresh()
	return e
}

// The light bar starts from what the keyboard holds, so that changing one of its
// settings does not reset the other two.
func initialProfile() (keyboard.Profile, error) {
	profile, err := keyboard.LoadProfile()
	saved := !errors.Is(err, fs.ErrNotExist)
	if saved && (err != nil || profile.Bar.Custom) {
		return profile, err
	}
	err = withDevice(func(dev keyboard.Device) error {
		settings, err := dev.ReadSettings()
		if err != nil {
			return err
		}
		current := keyboard.ProfileFromSettings(settings)
		if saved {
			profile.Bar = current.Bar
		} else {
			profile = current
		}
		return nil
	})
	if err != nil {
		fmt.Println("keyboard not readable:", err)
	}
	return profile, nil
}

func (e *editor) tapKey(key string) {
	switch e.tab {
	case tabColors:
		e.paintKey(key)
	case tabKeys:
		e.selectKey(key)
	}
}

func (e *editor) apply() {
	e.stopRecording()
	e.stopMusic()
	err := keyboard.SaveProfile(e.profile)
	if err == nil {
		err = withDevice(func(dev keyboard.Device) error {
			if _, err := dev.Backup(); err != nil {
				return fmt.Errorf("backup before writing: %w", err)
			}
			return dev.Apply(e.profile)
		})
	}
	if err != nil {
		e.status.SetText("Not applied.")
		dialog.ShowError(err, e.window)
		return
	}
	e.status.SetText("Applied to keyboard.")
}

func (e *editor) refresh() {
	e.syncing = true
	e.syncLighting()
	e.syncKeys()
	e.syncMacros()
	e.syncBar()
	e.syncing = false
	e.board.paint(e)
}

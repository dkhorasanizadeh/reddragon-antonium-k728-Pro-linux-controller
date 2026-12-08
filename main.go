package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strconv"
	"syscall"

	"reddragon/keyboard"
	"reddragon/music"
)

const usage = `usage:
  reddragon                            open the app window
  reddragon probe                      check the keyboard and back it up
  reddragon effects                    list lighting effects
  reddragon light <effect> [flags]     set the lighting effect
        -color 0..7 (7 = multicolor)  -speed 1..4  -brightness 0..4
  reddragon restore <backup-dir>       write a backup to the keyboard
  reddragon music                      light the keys to the music, Ctrl-C stops`

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	switch {
	case len(args) == 0:
		return runGUI()
	case len(args) == 1 && args[0] == "probe":
		return withDevice(probe)
	case len(args) == 1 && args[0] == "effects":
		listEffects()
		return nil
	case len(args) >= 2 && args[0] == "light":
		light, err := parseLight(args[1:])
		if err != nil {
			return err
		}
		return withDevice(func(dev keyboard.Device) error { return setLight(dev, light) })
	case len(args) == 1 && args[0] == "music":
		ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
		defer stop()
		return withDevice(func(dev keyboard.Device) error {
			return music.Run(ctx, dev, music.Style{Rainbow: true})
		})
	case len(args) == 2 && args[0] == "restore":
		return withDevice(func(dev keyboard.Device) error { return restore(dev, args[1]) })
	}
	return errors.New(usage)
}

func withDevice(action func(keyboard.Device) error) error {
	dev, err := keyboard.Open()
	if err != nil {
		return err
	}
	defer dev.Close()
	return action(dev)
}

func probe(dev keyboard.Device) error {
	id, err := dev.Identify()
	if err != nil {
		return fmt.Errorf("identify: %w", err)
	}
	fmt.Printf("identify reply: % x (K728 Pro: %t)\n", id, keyboard.IsK728(id))

	keymap, err := dev.ReadKeymap()
	if err != nil {
		return fmt.Errorf("read keymap: %w", err)
	}
	changed := 0
	for _, key := range keyboard.Keys {
		if got := keyboard.ActionOf(keymap, key); got != keyboard.FactoryAction(key) {
			fmt.Printf("  %-10s remapped to % x\n", key.Name, got)
			changed++
		}
	}
	fmt.Printf("keys remapped from factory: %d\n", changed)
	return backup(dev)
}

func listEffects() {
	for _, effect := range keyboard.Effects {
		fmt.Printf("%2d  %s\n", effect.Code, effect.Name)
	}
}

func parseLight(args []string) (keyboard.Light, error) {
	light := keyboard.Light{}
	effect, err := strconv.Atoi(args[0])
	if err != nil {
		return light, fmt.Errorf("effect must be a number, see `reddragon effects`")
	}
	light.Effect = effect
	flags := flag.NewFlagSet("light", flag.ContinueOnError)
	flags.IntVar(&light.Color, "color", keyboard.Keep, "0..7, 7 = multicolor")
	flags.IntVar(&light.Speed, "speed", keyboard.Keep, "1..4")
	flags.IntVar(&light.Brightness, "brightness", keyboard.Keep, "0..4")
	return light, flags.Parse(args[1:])
}

func setLight(dev keyboard.Device, light keyboard.Light) error {
	settings, err := dev.ReadSettings()
	if err != nil {
		return fmt.Errorf("read settings: %w", err)
	}
	next, err := keyboard.ApplyLight(settings, light)
	if err != nil {
		return err
	}
	if err := backup(dev); err != nil {
		return fmt.Errorf("backup before writing: %w", err)
	}
	if err := dev.WriteSettings(next); err != nil {
		return err
	}
	fmt.Println("lighting set to", keyboard.Effects[light.Effect].Name)
	return nil
}

func restore(dev keyboard.Device, dir string) error {
	if err := backup(dev); err != nil {
		return fmt.Errorf("backup before writing: %w", err)
	}
	if err := dev.Restore(dir); err != nil {
		return err
	}
	fmt.Println("restored from", dir)
	return nil
}

func backup(dev keyboard.Device) error {
	dir, err := dev.Backup()
	if err != nil {
		return err
	}
	fmt.Println("backup saved to", dir)
	return nil
}

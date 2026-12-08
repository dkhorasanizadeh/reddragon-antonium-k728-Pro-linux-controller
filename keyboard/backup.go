package keyboard

import (
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// Backup saves the two pages that can be read back and returns their directory.
func (d Device) Backup() (string, error) {
	settings, err := d.ReadSettings()
	if err != nil {
		return "", fmt.Errorf("read settings: %w", err)
	}
	keymap, err := d.ReadKeymap()
	if err != nil {
		return "", fmt.Errorf("read keymap: %w", err)
	}
	config, err := ConfigDir()
	if err != nil {
		return "", err
	}
	dir := filepath.Join(config, "backup", time.Now().Format("20060102-150405.000"))
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return "", err
	}
	if err := os.WriteFile(filepath.Join(dir, "settings.bin"), settings, 0o644); err != nil {
		return "", err
	}
	return dir, os.WriteFile(filepath.Join(dir, "keymap.bin"), keymap, 0o644)
}

func (d Device) Restore(dir string) error {
	settings, err := os.ReadFile(filepath.Join(dir, "settings.bin"))
	if err != nil {
		return err
	}
	keymap, err := os.ReadFile(filepath.Join(dir, "keymap.bin"))
	if err != nil {
		return err
	}
	if err := d.WriteKeymap(keymap); err != nil {
		return fmt.Errorf("write keymap: %w", err)
	}
	if err := d.WriteSettings(settings); err != nil {
		return fmt.Errorf("write settings: %w", err)
	}
	return nil
}

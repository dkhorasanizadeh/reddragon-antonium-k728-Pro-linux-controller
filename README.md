# reddragon

Linux management app for the Redragon K728 Pro (USB `258a:0049`), connected by
cable. It covers lighting effects, per-key colors, the light bar, key remapping,
macros and music lighting.

> **Use at your own risk.** This is an unofficial project, not affiliated with or
> endorsed by Redragon. It writes to the keyboard's flash memory using a
> reverse-engineered protocol, and has been tried on a single K728 Pro. It refuses
> to write to a keyboard that does not identify as that model, but many other
> keyboards share its USB ID: do not adapt it to another one without checking the
> memory addresses, as a wrong one can overwrite firmware.

Tried on Ubuntu 26.04. Needs Go 1.27, and PipeWire's `pw-record` for music
lighting. Configuring works over the cable only, not over 2.4G or Bluetooth.

## Setup

```sh
sudo apt install libgl1-mesa-dev xorg-dev libxkbcommon-dev
sudo cp 70-redragon-k728.rules /etc/udev/rules.d/
sudo udevadm control --reload
sudo udevadm trigger --subsystem-match=hidraw
go build -o reddragon .
```

To put `reddragon` on your `PATH` and in the app launcher, run `make install`
(it installs under `~/.local`; `make uninstall` removes it).

## Use

```sh
./reddragon                      # app window
./reddragon probe                # check the keyboard and back it up
./reddragon effects
./reddragon light 1 -color 0 -brightness 4
./reddragon restore <backup-dir>
./reddragon music                # until Ctrl-C
```

The app keeps its profile in `~/.config/reddragon/profile.json` and backs up the
keyboard to `~/.config/reddragon/backup/` before every write.

## Things to know

- **Apply** makes the keyboard match the profile: a key with no remap in the app
  is set back to its factory action.
- Backups hold lighting settings and the keymap. Colors and macros cannot be read
  back from the keyboard.
- Applying per-key colors overwrites all five per-key presets on the keyboard.
- The light bar offers only the keyboard's own modes and preset colors.
- Music lighting follows the default audio output through `pw-record`, and runs
  only while the app or `music` command does.
- Not supported: Fn-layer remapping, mapping a key to a mouse button or lighting
  function, and screen reactive lighting.

See `docs/PROTOCOL.md` for the wire protocol.

## License

MIT, see `LICENSE`.

# K728 Pro protocol

Derived by static analysis of `KeyboardDrv.exe` and `Cfg.ini` from Redragon's
`Redragon_K728WBB-RGB-PRO_Setup_V1.6.7_20241202_1_V1.exe`
(sha256 `ebfcb70d3845946725f97595458a361e8f4b2be7c1df69aabba017710797178b`).
Confirmed on hardware: identify, reading settings and keymap, their layout and
pointer entries, writing settings, keymap, per-key colours and macros, live
frames, and the light bar bytes. The effect colour table is not confirmed.

## Transport

HID feature reports on the vendor interface.

| Report | Size incl. ID | Use |
|---|---|---|
| `05` | 6 | send a read request |
| `06` | 1032 | page read reply and page write |
| `08` | 382 | live per-key LED frame, not stored |

Identify: set `05 81 00 00 00 00`, get report 5. Expected after the report ID:
`01 02 00 00 00 03 39` (`PSD` in `Cfg.ini`).

Read: set `05 <cmd> <page> 00 00 00`, wait 25 ms, get report 6. Reply is
`06 <cmd> <page> ..`, data starts at byte 8.

Write: set report 6 as `06` + 7-byte header + data, padded to 1032.

## Pages

| Page | Header | Data |
|---|---|---|
| settings | `03 B6 00 00 00 00 00` | 136 bytes, read with `83` |
| keymap | `04 D4 00 40 00 00 00` | 1024 bytes, read with `84` |
| colour table | `08 B8 00 40 00 00 00` | 21 bytes (7 RGB) per row; row 0 blank, effect n in row n |
| per-key colours | `09 BC 00 40 00 00 00`, `09 C0 ..` | 1890 bytes split in two pages |
| macros | `05 DC 00 40 00 00 00`, `E0`, `E4`, `E8` | 8 macros of 128 bytes per page |

Never write any other page. Sibling boards (K631) use `C6`/`D8`, which are wrong
here.

Vendor delays: 50 ms after colour table, per-key and keymap writes, 60 ms after
each macro page, 20 ms after settings. Write order: colour table, per-key,
macros, keymap, settings.

## Settings (offsets in the 136 data bytes)

Read, modify, write. Preserve unknown bytes.

| Offset | Meaning |
|---|---|
| `06` | `5A A5`, present from the factory |
| `0C` | 1 when the effect is Self-define, else 0 (factory page holds 1 with effect 12) |
| `0D` | effect code 1..21, 0 = off |
| `0E` | `20` + per-key colour group (0..4) |
| `14` | light bar mode: 0 off, 1 multicolour wave, 2 colour change, 3 solid, 4 heartbeat |
| `15` | light bar colour: red, green, blue, yellow, purple, cyan, white (0 and 1 observed, rest from the manual's order) |
| `17` | light bar speed: 0 slow, 1 medium, 2 fast |
| `1C`, `1D` | `FF FF` |
| `1C + 2n` | effect n (1..20): colour index in low nibble (0..6, 7 = multicolour) |
| `1D + 2n` | speed (1..4) in high nibble, brightness (0..4) in low |
| `46` | `5A A5`, written by the vendor program on save, absent from the factory |

Which effects take speed, colour and multicolour: `LedOptN` in `Cfg.ini`
(`hw,preview,speed,light,direction,multicolour,colour`). No effect on this model
takes a direction.

## Live frames

Set report 8: `08 0A 7A 01` + 126 RGB triples indexed by `Key.Matrix`. Not
stored in flash. Rewriting the settings page brings the stored effect back.

## Per-key colours

5 groups of 378 bytes. Byte `(group*3 + channel)*126 + led`, channel 0 = R,
1 = G, 2 = B. `led` is `Key.LED` (row-major).

## Keymap

4 bytes per entry. `0x000..0x20F`: 132 entries indexed by `Key.Matrix`
(column-major). `0x210..0x2CF` and `0x2D0..0x38F`: two Fn tables of 48 entries.

| Entry | Action |
|---|---|
| `00 00 <modifiers> <HID usage>` | key or shortcut |
| `02 00 00 <n>` | pointer: normal action is at `0x210 + 4n`, Fn action at `0x2D0 + 4n` |
| `04 00 <hi> <lo>` | consumer (media) usage |
| `06 00 00 <E0..E7>` | modifier key |
| `10 00 <loop> <slot>` | macro; loop 1 = fixed count, 2 = until release, 4 = until a key is pressed |
| `20 00 00 00` | the Fn key |

Types `0B`..`12` appear only in the Fn table (built-in lighting and system
functions). To remap a key that has a pointer entry, write the table entry and
keep the pointer.

## Macros

128 bytes per slot, 32 slots. Bytes 0-1: repeat count, big-endian. Then events:

- delay <= 127 ms: `<flag|delay> <usage>`, delay at least 3
- longer: `<flag|max(delay%100,3)> <usage> 00 03 <hi> <lo>` of `delay/100`

`flag` is `00` for press and `80` for release.
Usages `E0..E7` are modifiers, `F0..F2` mouse buttons.

## 2.4G receiver

`25a7:fa70` ("Compx 2.4G Wireless Receiver"). It has no 1032-byte or 382-byte
feature report, only a 7-byte vendor feature report 6 (usage page `FF02`) and a
7-byte vendor input report 2 (`FF01`). Their commands are unknown, and the vendor
program for this model only looks for `258a:0049`, so configuration is cable only.

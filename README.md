# tinyutils

Small apps for boards with a touchscreen, made with
[TinyWidget](https://github.com/tinywidget/tinywidget) and TinyGo. They also
run in a window on a PC. The launcher has all of them in one program; each is
also a program by itself, in its own folder.

<p align="center">
  <img src="docs/home.png" width="30%" alt="The launcher's home page with ten apps">
  <img src="docs/calculator.png" width="30%" alt="The calculator">
  <img src="docs/timer.png" width="30%" alt="The timer, with a ring that runs out">
</p>
<p align="center">
  <img src="docs/minesweeper.png" width="30%" alt="Minesweeper">
  <img src="docs/solitaire.png" width="30%" alt="Solitaire">
  <img src="docs/dark.png" width="30%" alt="The launcher in the dark theme">
</p>

| Program | |
| --- | --- |
| [`launcher`](#launcher) | a home page that opens the others |
| [`calculator`](#calculator) | an ordinary calculator that counts in decimals |
| [`timer`](#timer) | a timer and a stopwatch with laps |
| [`alarm`](#alarm-clock) | alarms at a time of day, on the days you choose |
| [`notes`](#notes) | lists with lines to tick off, such as for shopping |
| [`converter`](#converter) | units of ten kinds, also for cooking |
| [`minesweeper`](#minesweeper) | three levels, with flags by a long touch |
| [`game2048`](#2048) | slide and merge tiles, with undo |
| [`sudoku`](#sudoku) | three levels, with notes and best times |
| [`solitaire`](#solitaire) | Klondike, by tapping or dragging, with undo |
| [`settings`](#settings) | Wi-Fi, light or dark, time zone and time |

| Board | Screen | Wi-Fi, sound | Target |
| --- | --- | --- | --- |
| Guition JC4880P443C (ESP32-P4) | 480x800, 4.3 inches | yes | `targets/jc4880p443.json` |
| Waveshare ESP32-S3-Touch-LCD-3.5B | 320x480, 3.5 inches | not yet | `targets/waveshare-s3lcd35b.json` |

## Run them

The tinywidget repository has to be next to this folder (see `replace` in
`go.mod`):

    git clone https://github.com/tinywidget/tinywidget
    git clone https://github.com/tinywidget/tinyutils
    cd tinyutils

On a PC:

    go run ./launcher
    go run ./launcher -small    # like the 3.5 inch screen

On a board, with TinyGo 0.45, from this folder:

    tinygo flash -target=targets/jc4880p443.json -serial=usb -port /dev/serial/by-id/usb-... ./launcher
    tinygo flash -target=targets/waveshare-s3lcd35b.json -port /dev/serial/by-id/usb-... ./launcher

`ls /dev/serial/by-id` shows the whole names. With two boards connected, take
care to pick the right one.

On a PC, Wi-Fi is a pretend one, and its password is "password". What the apps
save goes to `tinyutils` in the folder for settings, `~/.config` on Linux.

`go test ./...` uses the apps with a pretend finger, at both sizes of screen.
With `SHOTS=/some/folder` it saves pictures of them there.

## How fast it is

Measured on the Guition board, with its processor at 180 MHz:

| | |
| --- | --- |
| Memory in use after opening every app three times, at most | 154 of 202 KB |
| Saving to the flash | about 66 ms |
| Frames shown while the processor was blocked for 300 ms | all, one every 16.4 ms |

A save erases flash, which blocks the processor for about 15 ms. So before it, the
display gets a queue of frames that it shows by itself. Without that, the screen
flashed.

TinyWidget's README has
[how fast scrolling is](https://github.com/tinywidget/tinywidget#how-fast-it-is).

## Launcher

- Tap a tile to open an app, and the arrow at the top left to come back.
- Apps stay as they were: a calculation, a game, a timer. The clocks of the
  games stop while nobody sees them; the timer and the stopwatch go on, and the
  timer's tile shows the time left.
- The timer and the alarm clock cover whatever is open when they ring, and
  after that it is there again.
- Light or dark goes for all apps, from any page.
- There isn't enough memory to keep all apps open. Most save what they know,
  and their pages are made again each time. The calculator's page stays, and
  the timer's while it has something to do.

## What stays after a restart

Settings, alarms, notes, the converter's units, and the games with their best
times. The calculation, the timer and the stopwatch don't.

On a board this is in 64 KB of the flash: on the Guition from 0xF80000 to
0xF8FFFF, on the Waveshare at the end. Another program that writes there
destroys it. If
something else is there already, the apps leave it alone and can't save.

**Nothing is encrypted, not even the Wi-Fi password.** Someone who has the
board can read it. "Forget this network" in Settings erases it.

## Calculator

- **× and ÷ come first:** 2 + 3 × 4 is 14. The calculation is shown above the
  number, so one can see why.
- **Numbers** are decimal, not `float64`, so 0.1 + 0.2 is 0.3. They have 18
  digits, of which 12 are shown; the others hide rounding, so 1 ÷ 3 × 3 is 1.
  What is left when 16 or more leading digits cancel counts as 0.
- **Long results** get a smaller font, and from 1e12 on they look like 1.5e18.
  Above 9.99e99 it says "Number too big".
- **=** again repeats the last step: 2 + 3 = = is 8.
- **%** after + or – is a part of what stands before it: 200 + 10% is 220.
  Anywhere else it divides by 100.
- **Backspace** goes back over the whole calculation, also after = or an error,
  such as to change the 0 in 5 ÷ 0.
- On a PC the keyboard works too: Enter is =, and C or Delete clears.

## Minesweeper

- A tap digs. The first one is always safe and opens an area.
- A long touch puts a flag or takes it off. Or switch from Dig to Flag at the
  bottom, and a tap does it.
- A tap on a number that has all its flags opens the other cells around it.
- The level is at the top; tap it for another one and for the best times, which
  are kept. At 480x800 they are 6 x 8, 7 x 9 and 8 x 10
  cells. A smaller screen has fewer, so that a finger still fits a cell.
- The game is saved after each move.

## Timer

- **Timer:** turn the wheels or tap a number above or below the middle, or take
  a preset, then Start. The marks of the ring go out as time passes.
- When it ends, the whole screen flashes and tells how long ago that was, until
  someone taps it, whichever page is open. The Guition board also beeps, if a
  loudspeaker is connected.
- **Stopwatch:** hundredths of a second and up to 99 laps, the last one on top.
- Both go on while the other one is shown, and go by the clock, so a slow
  screen doesn't make them wrong. A restart of the board ends them.

## Alarm clock

- Up to 12 alarms, each once or on chosen days of the week.
- **Snooze** rings again after 5 minutes. The sound ends by itself after 10
  minutes.
- The board has to know what time it is, from Wi-Fi or from Settings, and has
  to be on. It forgets the time when it loses power, and gets it again when it
  is back on Wi-Fi.
- On the 3.5 inch board an alarm only flashes.

## Notes

- Any number of lists. The first page shows how many lines of each are open.
- Enter adds a line and keeps the keyboard for the next one. Enter without any
  text puts it away.
- A tap on the box ticks a line off, a tap on the text changes it.
- The three dots rename a list, delete what is ticked, or delete the list. That
  can be undone until the next change.
- There is room for about 4 KB in all; it shows how much is left. A line has up
  to 300 characters, a name up to 40.

## Converter

- Length, weight, temperature, volume, area, speed, time, data, pressure and
  energy. Type the upper number, and the lower one follows. The arrows swap
  them.
- For cooking it has US cups and spoons as well as metric ones of 250, 15 and
  5 ml.
- The factors are exact, except that months and years are averages. The sources
  are in `converter/units/units.go`.
- It shows 8 digits, and from 1e12 on numbers like 1.5e18.
- ± is there for temperatures only. It says so if one is below absolute zero.

## 2048

- Swipe anywhere. On a PC there are the keys W, A, S and D, and U for Undo.
- Undo goes back up to 20 moves.
- After 2048 you can go on, up to 131072.

## Sudoku

- Tap a cell, then a digit. The same digit again takes it away. The small number
  on a digit is how many are still missing.
- **Notes** puts small digits into a cell. Those that a new digit rules out go
  away by themselves.
- A digit that is twice in a row, a column or a box is red and underlined.
- The levels are at the top, with their best times. None needs a guess: Easy
  only takes looking at the boxes, Medium also at rows and columns, and Hard at
  pairs.
- There are 100 puzzles for each level, shuffled each time, and each has one
  solution. `go run ./sudoku/seeds` looks for them.
- On a PC: the digits, Backspace, N for Notes, U for Undo and W, A, S and D.

## Solitaire

- A tap moves a card to the best place, to the foundations first. Or drag it;
  it glides back from a wrong place.
- "New" asks whether to draw one or three cards, and has the best time for each.
- Undo goes back up to 500 moves, also after a restart.
- "Finish" appears when all that is left is to put the cards away.

## Settings

- **Wi-Fi** lists the networks. The board joins the last one by itself after a
  restart, if you let it remember the password.
- **Dark theme**, also from the button at the top of most pages.
- **Time zone**, of 32, with their summer time.
- **Time** comes from pool.ntp.org over Wi-Fi. Without that it can be set by
  hand, until the board loses power. It can be shown with 24 hours or 12.

## Add an app

1. Make a folder for it. Put what it does in one package and its page in
   another, `ui`, so that both can be tested on their own. `ui` has a `New`,
   which returns the page, and an `Icon`, which draws on a square of 32 x 32.
2. Start the page's top row with a `look.BackButton`. It can be seen only when
   the app was opened from the launcher.
3. Copy `main.go` from `minesweeper` and change the import and the name. An app
   that needs Wi-Fi or the time of day calls `run.Online` instead of `run.Main`.
4. To save something, add a slot to the end of the list in `keep/keep.go`. Call
   `keep.Load` in `New`, and `keep.Later` after each change.
5. Add a line to `launcher/ui/apps.go`:

       {"Notes", notes.Icon, func(*Home) tw.Widget { return notes.New() }, saved},

   The last word says how long its page is kept: `saved` drops it when it
   closes, `stays` keeps it, and `early` also makes it at the start. An app that
   `stays` can have a method `Idle` that says when it may be dropped after all.
6. Take colours from the theme and sizes from `t.Px`, so that it fits both
   themes and both screens.
7. Add it to the table above and its program to `.gitignore`.

A page is told when it opens and closes if it has the methods `Mount` and
`Unmount`. `App()` is nil while it is
closed, so keep it from `Mount` for what goes on in the background, such as
with `look.Frames`.

Drawing a frame shouldn't need memory on the board. Tests on the PC miss some
of that; look for functions that run in every frame in what
`tinygo build -print-allocs=tinyutils ...` lists.

To check a board and the memory, add `-tags=diag` to a build of the launcher. It
then tries the flash, the sound and Wi-Fi, opens every app three times, and tells
on USB how much memory is in use. On the Guition board that is at most 154 of 202
KB.

To add a board, put its target in `targets` and a file like `run/guition.go` in
`run`.

| Folder | Shared by the apps |
| --- | --- |
| `look` | light and dark colours, a few widgets, drawing icons, moving things |
| `run` | shows an app on a PC or a board |
| `keep` | saves things in the flash, or in files on a PC |
| `prefs` | the settings that all apps share |
| `clock` | the time of day, time zones, and asking a time server |
| `wifi` | joins a network and stays in it |
| `beep` | the sound of an alarm |
| `targets` | TinyGo's settings for the boards, from tinywidget |
| `tools/fonts` | makes the fonts that the toolkit doesn't have |

## Licence

Copyright 2026 John Harris. Licensed under the Apache License, Version 2.0, see
[LICENSE](LICENSE). It contains work of others, whose licences are in
[licenses](licenses):

- The letters are the Go fonts, from Bigelow & Holmes (BSD 3-clause,
  `go-fonts.txt`).
- `targets` comes from TinyGo (BSD 3-clause, `tinygo.txt`).
- Parts of `beep` and `wifi` follow Espressif's ESP-IDF (Apache License 2.0).

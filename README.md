# tinyutils

Small apps for boards with a touchscreen, made with
[TinyWidget](https://github.com/tinywidget/tinywidget) and TinyGo. They also
run in a window on a PC. The launcher has all of them in one program; each is
also a program by itself, in its own folder.

| Program | |
| --- | --- |
| [`launcher`](#launcher) | a home page that opens the others |
| [`calculator`](#calculator) | an ordinary calculator that counts in decimals |
| [`minesweeper`](#minesweeper) | three levels, with flags by a long touch |
| [`timer`](#timer) | a timer and a stopwatch with laps |

| Board | Screen | Target |
| --- | --- | --- |
| Guition JC4880P443C (ESP32-P4) | 480x800, 4.3 inches | `targets/jc4880p443.json` |
| Waveshare ESP32-S3-Touch-LCD-3.5B | 320x480, 3.5 inches | `targets/waveshare-s3lcd35b.json` |

## Run them

The tinywidget repository has to be next to this folder (see `replace` in
`go.mod`). On a PC:

    go run ./launcher
    go run ./launcher -small    # like the 3.5 inch screen

On a board, with TinyGo 0.45, from this folder:

    tinygo flash -target=targets/jc4880p443.json -serial=usb -port /dev/serial/by-id/usb-... ./launcher
    tinygo flash -target=targets/waveshare-s3lcd35b.json -port /dev/serial/by-id/usb-... ./launcher

`ls /dev/serial/by-id` shows the whole names. With two boards connected, take
care to pick the right one.

`go test ./...` uses the apps with a pretend finger, at both sizes of screen.
With `SHOTS=/some/folder` it saves pictures of them there.

## Launcher

- Tap a tile to open an app, and the arrow at the top left to come back.
- Apps stay as they were: a calculation, a game, a timer. The clock of
  Minesweeper stops while nobody sees the game; the timer and the stopwatch go
  on, and the timer's tile shows the time left.
- When the timer ends, the alarm covers whatever is open. A tap brings that
  back.
- Light or dark goes for all apps, from any page.
- An app's page is made when it is first opened, and kept from then on.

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
  are kept until the program ends. At 480x800 they are 6 x 8, 7 x 9 and 8 x 10
  cells. A smaller screen has fewer, so that a finger still fits a cell.

## Timer

- **Timer:** turn the wheels or tap a number above or below the middle, or take
  a preset, then Start. The marks of the ring go out as time passes.
- When it ends, the whole screen flashes and tells how long ago that was, until
  someone taps it, whichever page is open. The board has no sound yet: for one,
  give `ui.New` something with the two methods of `ui.Signal`.
- **Stopwatch:** hundredths of a second and up to 99 laps, the last one on top.
- Both go on while the other one is shown, and go by the clock, so a slow
  screen doesn't make them wrong. A restart of the board ends them.
- There is no alarm at a time of day, because without Wi-Fi the board doesn't
  know what time it is.

## Add an app

1. Make a folder for it. Put what it does in one package and its page in
   another, `ui`, so that both can be tested on their own. `ui` has a `New`,
   which returns the page, and an `Icon`, which draws on a square of 32 x 32.
2. Start the page's top row with a `look.BackButton`. It can be seen only when
   the app was opened from the launcher.
3. Copy `main.go` from `minesweeper` and change the import and the name.
4. Add a line to `launcher/ui/apps.go`:

       {"Notes", notes.Icon, func(*Home) tw.Widget { return notes.New() }},

5. Take colours from the theme and sizes from `t.Px`, so that it fits both
   themes and both screens.
6. Add it to the table above and its program to `.gitignore`.

The page stays in memory while it is closed. It is told when it opens and
closes if it has the methods `Mount` and `Unmount`. `App()` is nil while it is
closed, so keep it from `Mount` for what goes on in the background, such as
with `look.Frames`.

Drawing a frame shouldn't need memory on the board. Tests on the PC miss some
of that; look for functions that run in every frame in what
`tinygo build -print-allocs=tinyutils ...` lists.

To add a board, put its target in `targets` and a file like `run/guition.go` in
`run`.

| Folder | Shared by the apps |
| --- | --- |
| `look` | light and dark colours, a few widgets, drawing icons, moving things |
| `run` | shows an app on a PC or a board |
| `targets` | TinyGo's settings for the boards, from tinywidget |
| `tools/fonts` | makes the fonts that the toolkit doesn't have |

The letters are the Go fonts (Bigelow & Holmes, BSD licence); `targets` comes
from TinyGo (BSD licence). See tinywidget's `THIRD_PARTY.md`.

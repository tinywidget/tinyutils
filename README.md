# tinyutils

Small apps for the Guition JC4880P443C (ESP32-P4, 480x800 touchscreen), made
with [TinyWidget](https://github.com/tinywidget/tinywidget) and TinyGo. They
also run in a window on a PC. Each app is a program in its own folder.

| App | |
| --- | --- |
| [`calculator`](#calculator) | an ordinary calculator that counts in decimals |
| [`minesweeper`](#minesweeper) | three levels, with flags by a long touch |
| [`timer`](#timer) | a timer and a stopwatch with laps |

## Run them

The tinywidget repository has to be next to this folder (see `replace` in
`go.mod`). On a PC:

    go run ./calculator

On the board, with TinyGo 0.45, from this folder:

    tinygo flash -target=targets/jc4880p443.json -serial=usb -port /dev/serial/by-id/usb-Espressif_... ./calculator

`ls /dev/serial/by-id` shows the whole name.

`go test ./...` uses the apps with a pretend finger, at 480x800 and at 320x480.
With `SHOTS=/some/folder` it saves pictures of them there.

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
- On a PC the keyboard works too: Enter is =, Escape is C.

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
  someone taps it, whichever tab is open. The board has no sound yet: for one,
  give `ui.New` something with the two methods of `ui.Signal`.
- **Stopwatch:** hundredths of a second and up to 99 laps, the last one on top.
- Both go on while the other one is shown, and go by the clock, so a slow
  screen doesn't make them wrong. A restart of the board ends them.
- There is no alarm at a time of day, because without Wi-Fi the board doesn't
  know what time it is.

## Add an app

1. Make a folder for it. Put what it does in one package and its page in
   another, `ui`, so that both can be tested on their own.
2. Copy `main_pc.go` and `main_board.go` from `minesweeper`, and change the
   import and the title.
3. Take colours from the theme and sizes from `t.Px`, so that it fits both
   themes and both sizes of screen.
4. Drawing a frame shouldn't need memory on the board either. Tests on the PC
   miss some of that; look for functions that run in every frame in what
   `tinygo build -print-allocs=tinyutils ...` lists.
5. Add it to the table above and its program to `.gitignore`.

| Folder | Shared by the apps |
| --- | --- |
| `look` | light and dark colours, the button for those, a switch between two things, drawing icons |
| `targets` | TinyGo's settings for the board, from tinywidget |
| `tools/fonts` | makes the fonts that the toolkit doesn't have |

The letters are the Go fonts (Bigelow & Holmes, BSD licence); `targets` comes
from TinyGo (BSD licence). See tinywidget's `THIRD_PARTY.md`.

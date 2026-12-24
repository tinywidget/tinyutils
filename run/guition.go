//go:build esp32p4

package run

import (
	"time"
	"unsafe"

	tw "github.com/tinywidget/tinywidget"
	"github.com/tinywidget/tinywidget/backend/jc4880"

	"tinyutils/keep"
	"tinyutils/wifi"
	"tinyutils/wifi/radio"
)

// open starts the Guition JC4880P443C, with 480x800 pixels on 4.3 inches.
func open() (board, error) {
	b, err := jc4880.Open()
	if err != nil {
		return nil, err
	}
	keep.Hold = b.Hold
	return b, nil
}

var wireless radio.Radio

// Online is Main for an app that needs Wi-Fi or the time of day.
func Online(title string, new func() tw.Widget) {
	load()
	wifi.Board.Radio = &wireless
	wifi.Board.Start()
	start := time.Now()
	if err := wireless.Open(); err != nil { // a scan or a join will try again
		println("Wi-Fi:", err.Error())
	}
	println("Wi-Fi started in ms", time.Since(start).Milliseconds())
	goBig(func() { show(title, new) })
	wifi.Board.Work() // this goroutine has nothing else to do
}

// Laying out and drawing nested widgets takes up to 13 KB of stack, and nothing
// else here more than 6 KB. TinyGo has one stack size for all goroutines,
// default-stack-size in targets/jc4880p443.json. If that were enough for the
// widgets, too little memory would be left for Wi-Fi. So the widgets' goroutine
// is started with a size of its own, by the function that a go statement calls.

const bigStack = 16 << 10

//go:linkname startTask internal/task.start
func startTask(fn uintptr, args unsafe.Pointer, stackSize uintptr)

// goBig is "go f()" with a stack of bigStack bytes.
func goBig(f func()) {
	enter := callBoxed
	// A func value is two words: what a closure captured, and the code.
	code := (*[2]uintptr)(unsafe.Pointer(&enter))[1]
	startTask(code, unsafe.Pointer(&f), bigStack)
}

func callBoxed(f unsafe.Pointer) { (*(*func())(f))() }

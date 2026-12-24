//go:build tinygo && diag

package run

import (
	"runtime"
	"time"

	"tinyutils/beep"
	"tinyutils/clock"
	"tinyutils/keep"
	"tinyutils/wifi"
)

// With -tags=diag, the board tells on USB serial what is in the flash, and
// every few seconds how much memory is left and how Wi-Fi is.

func diagStart() {
	time.Sleep(2 * time.Second) // let the USB serial port come back
	f := keep.Default()
	p := make([]byte, 4096)
	for n := range keep.Sectors {
		err := f.Read(n, p)
		used := 0
		for _, b := range p {
			if b != 0xFF {
				used++
			}
		}
		println("sector", n, "used", used, "ok", err == nil, "ours", string(p[:4]) == "TUt1")
	}
	// Write to a slot that isn't used yet, and leave it blank again.
	keep.Use(f)
	if keep.Load(keep.Converter) == nil {
		v := make([]byte, 3000)
		for i := range v {
			v[i] = byte(i * 7)
		}
		for range 3 {
			v[0]++
			start := time.Now()
			err := keep.Save(keep.Converter, v)
			took := time.Since(start).Milliseconds()
			println("saved", err == nil, "ms", took, "same", string(keep.Load(keep.Converter)) == string(v))
		}
		f.Erase(2 * int(keep.Converter))
		f.Erase(2*int(keep.Converter) + 1)
		println("blank again", keep.Load(keep.Converter) == nil)
	}
}

var (
	diagNext time.Time
	diagTurn int
	diagPage any
)

func diagTick(now time.Time) {
	if now.Before(diagNext) {
		return
	}
	diagNext = now.Add(700 * time.Millisecond)
	if diagTurn == 2 { // a short beep
		start := time.Now()
		var b beep.Beeper
		b.Start()
		took, from, moved := time.Since(start).Milliseconds(), beep.Playing(), 0
		for range 50 {
			time.Sleep(20 * time.Millisecond)
			if at := beep.Playing(); at != from {
				from = at
				moved++
			}
		}
		b.Stop()
		println("sound started in ms", took, "- moved", moved, "times of 50")
	}
	if diagTurn++; diagTurn == 4 && wifi.Board.Radio != nil && !wifi.Board.Busy() {
		println("scan")
		wifi.Board.Scan(func(found []wifi.Network, err error) {
			println("scan found", len(found), "ok", err == nil)
		})
	}
	did := ""
	if t, ok := diagPage.(interface{ Tour() string }); ok && diagTurn > 5 {
		did = t.Tour()
	}
	runtime.GC()
	var m runtime.MemStats
	runtime.ReadMemStats(&m)
	state := -1
	if wifi.Board.Radio != nil {
		state = int(wifi.Board.Radio.Status().State)
	}
	t, _ := clock.Now()
	println("heap", m.HeapInuse, "of", m.HeapSys, "wifi", state, "clock", clock.Known(), t.Hour(), t.Minute(), did, "gc ms", time.Since(now).Milliseconds())
}

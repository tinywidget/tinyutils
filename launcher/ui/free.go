package ui

import "runtime"

// free makes the memory of a dropped page free at once, so that the next page
// has the room.
//
// TinyGo's garbage collector looks for pointers in all of a goroutine's stack,
// also in the part that isn't in use. What earlier calls left there can keep
// whole pages alive, so it is overwritten first.
func free() {
	wipe(wipeDepth)
	runtime.GC()
}

// wipeDepth calls of wipe use nearly 11 KB. The stack has 16 KB, of which
// drawing a page needs up to 13 KB.
const wipeDepth = 44

//go:noinline
func wipe(depth int) {
	var b [54]uintptr // on a board, 216 bytes; TinyGo would put more than 256 on the heap
	blank(&b)
	if depth > 1 {
		wipe(depth - 1)
	}
	wiped += b[depth%len(b)] // or the compiler sees that nobody needs b, and leaves it out
}

var wiped uintptr

//go:noinline
func blank(b *[54]uintptr) {
	for i := range len(b) {
		b[i] = 0
	}
}

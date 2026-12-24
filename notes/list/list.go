// Package list has the lists of the notes app, without a screen. All of them
// together never get bigger than what can be saved.
package list

import (
	"encoding/binary"
	"errors"
	"strings"
)

// List is a title with lines below it.
type List struct {
	Title string
	Lines []Line
}

// Line is a line of text that can be ticked off.
type Line struct {
	Text string
	Done bool
}

// Open is how many lines aren't ticked off.
func (l *List) Open() int {
	n := 0
	for i := range l.Lines {
		if !l.Lines[i].Done {
			n++
		}
	}
	return n
}

// Book is all lists. Change them only with its methods.
type Book struct {
	Lists []*List

	max    int
	size   int // of what Save returns
	buf    []byte
	undo   func()
	undoes string
}

const (
	version = 1

	// What is saved is the version, and then for each list the length of its
	// title in one byte, the title, and the number of lines in two bytes. A
	// line has two bytes with its length times 2, plus 1 if it is ticked off,
	// and its text.
	listExtra = 1 + 2
	lineExtra = 2

	maxTitle = 255 // in bytes
	maxLine  = 1<<15 - 1
	maxLines = 1<<16 - 1
)

var (
	ErrFull  = errors.New("The memory is full")
	ErrLong  = errors.New("That is too long")
	ErrEmpty = errors.New("There is nothing in it")
)

// Load makes a Book from what Save returned, or an empty one if that is
// damaged. max is how many bytes can be saved.
func Load(b []byte, max int) *Book {
	// The buffer is made now, because later there may be no free piece of
	// memory on the board that is big enough.
	k := &Book{max: max, buf: make([]byte, 0, max)}
	if lists, ok := decode(b); ok && len(b) <= max {
		k.Lists = lists
	}
	k.size = 1
	for _, l := range k.Lists {
		k.size += l.size()
	}
	return k
}

func (l *List) size() int {
	n := listExtra + len(l.Title)
	for i := range l.Lines {
		n += lineExtra + len(l.Lines[i].Text)
	}
	return n
}

func decode(b []byte) (lists []*List, ok bool) {
	if len(b) == 0 || b[0] != version {
		return nil, false
	}
	b = b[1:]
	for len(b) > 0 {
		n := int(b[0])
		if len(b) < listExtra+n {
			return nil, false
		}
		l := &List{Title: string(b[1 : 1+n])}
		count := int(binary.LittleEndian.Uint16(b[1+n:]))
		b = b[listExtra+n:]
		if count*lineExtra > len(b) {
			return nil, false
		}
		l.Lines = make([]Line, count)
		for i := range l.Lines {
			if len(b) < lineExtra {
				return nil, false
			}
			head := int(binary.LittleEndian.Uint16(b))
			n := head >> 1
			if b = b[lineExtra:]; len(b) < n {
				return nil, false
			}
			l.Lines[i] = Line{Text: string(b[:n]), Done: head&1 == 1}
			b = b[n:]
		}
		lists = append(lists, l)
	}
	return lists, true
}

// Save returns what Load needs. It is good until the next Save.
func (k *Book) Save() []byte {
	b := append(k.buf[:0], version)
	for _, l := range k.Lists {
		b = append(b, byte(len(l.Title)))
		b = append(b, l.Title...)
		b = binary.LittleEndian.AppendUint16(b, uint16(len(l.Lines)))
		for _, line := range l.Lines {
			head := uint16(len(line.Text)) << 1
			if line.Done {
				head |= 1
			}
			b = binary.LittleEndian.AppendUint16(b, head)
			b = append(b, line.Text...)
		}
	}
	return b
}

// Free is how many bytes of memory are left.
func (k *Book) Free() int { return k.max - k.size }

// RoomForList is how long the title of a new list can be, in bytes. It is
// less than 0 if there is no room even for an empty one.
func (k *Book) RoomForList() int { return k.Free() - listExtra }

// RoomForLine is the same for a new line.
func (k *Book) RoomForLine() int { return k.Free() - lineExtra }

// grow takes n more bytes, or gives some back. Every change starts with it,
// and after that there is nothing left to undo.
func (k *Book) grow(n int) error {
	if n > 0 && n > k.Free() {
		return ErrFull
	}
	k.size += n
	k.undo, k.undoes = nil, ""
	return nil
}

// clean checks a text and takes the space around it away.
func clean(s string, longest int) (string, error) {
	switch s = strings.TrimSpace(s); {
	case s == "":
		return s, ErrEmpty
	case len(s) > longest:
		return s, ErrLong
	}
	return s, nil
}

// AddList makes a new list below the others.
func (k *Book) AddList(title string) (*List, error) {
	title, err := clean(title, maxTitle)
	if err == nil {
		err = k.grow(listExtra + len(title))
	}
	if err != nil {
		return nil, err
	}
	l := &List{Title: title}
	k.Lists = append(k.Lists, l)
	return l, nil
}

// Rename changes the title of a list.
func (k *Book) Rename(l *List, title string) error {
	title, err := clean(title, maxTitle)
	if err == nil {
		err = k.grow(len(title) - len(l.Title))
	}
	if err == nil {
		l.Title = title
	}
	return err
}

// Add puts a new line at the end of a list.
func (k *Book) Add(l *List, text string) error {
	text, err := clean(text, maxLine)
	if err == nil && len(l.Lines) == maxLines {
		err = ErrLong
	}
	if err == nil {
		err = k.grow(lineExtra + len(text))
	}
	if err == nil {
		l.Lines = append(l.Lines, Line{Text: text})
	}
	return err
}

// Edit changes the text of line i.
func (k *Book) Edit(l *List, i int, text string) error {
	text, err := clean(text, maxLine)
	if err == nil {
		err = k.grow(len(text) - len(l.Lines[i].Text))
	}
	if err == nil {
		l.Lines[i].Text = text
	}
	return err
}

// Tick ticks line i off, or takes the tick away.
func (k *Book) Tick(l *List, i int, done bool) {
	k.grow(0)
	l.Lines[i].Done = done
}

// Delete deletes line i.
func (k *Book) Delete(l *List, i int) {
	k.keep(l, func(j int) bool { return j != i }, "Line deleted")
}

// DeleteDone deletes all lines that are ticked off.
func (k *Book) DeleteDone(l *List) {
	k.keep(l, func(j int) bool { return !l.Lines[j].Done }, "Ticked lines deleted")
}

// keep deletes the lines for which ok is false.
func (k *Book) keep(l *List, ok func(i int) bool, what string) {
	before, freed := l.Lines, 0
	var left []Line // not in the same memory, so that before stays as it is
	for i, line := range before {
		if ok(i) {
			left = append(left, line)
		} else {
			freed += lineExtra + len(line.Text)
		}
	}
	if freed == 0 {
		return
	}
	k.grow(-freed)
	l.Lines = left
	k.canUndo(what, func() {
		k.grow(freed)
		l.Lines = before
	})
}

// DeleteList deletes a list.
func (k *Book) DeleteList(l *List) {
	for i := range k.Lists {
		if k.Lists[i] != l {
			continue
		}
		k.grow(-l.size())
		k.Lists = append(k.Lists[:i], k.Lists[i+1:]...)
		k.canUndo("List deleted", func() {
			k.grow(l.size())
			k.Lists = append(k.Lists, nil)
			copy(k.Lists[i+1:], k.Lists[i:])
			k.Lists[i] = l
		})
		return
	}
}

func (k *Book) canUndo(what string, undo func()) { k.undoes, k.undo = what, undo }

// CanUndo says what Undo would bring back, or "" if there is nothing. That
// lasts until the next change, so there is always room for it.
func (k *Book) CanUndo() string { return k.undoes }

// Undo brings back what was deleted last.
func (k *Book) Undo() {
	if k.undo != nil {
		k.undo()
	}
}

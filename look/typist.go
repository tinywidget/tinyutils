package look

// Typist is a page that can be used with a PC's keyboard. It gets what is
// typed, '\n' for Enter, '\b' for Backspace and 0x7F for Delete.
type Typist interface{ Type(r rune) }

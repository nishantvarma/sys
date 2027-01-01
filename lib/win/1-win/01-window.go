// Window is a window on a desktop.
type Window interface {
	Events() <-chan Event // closed when the window is

	// Draw shows pic, opaque and the caller's on return, and each slot
	// where it is in that. One that is not named ends, with what is in it
	Draw(pic *image.RGBA, slots map[int]Slot)
	Shape(s Shape)         // how the pointer looks
	Point(at image.Point)  // moves the pointer
	Copy(sel, text string) // to tty.Clipboard or tty.Primary
	Paste(sel string)      // asks for its text, which comes as a Key
	Full()                 // turns full screen on or off
	Alert()                // asks the person for a look, as a bell does
	// Slot makes one of a size, out of sight, and says its number
	Slot(size image.Point) int

	// Keys gives what is typed to the window in a slot, or with 0 to this
	// one, which has it too where none there takes keys. Of a key for that
	// window only ` is heard here, with none held, or where all is set
	// every one. What is typed after one that is heard, and the press that
	// is heard in a slot, wait till Heard says the time of that, half a
	// second at most
	Keys(slot int, all bool)
	// Heard has the rest go on, and where pass is set the window that the
	// key or the press was for has it first, as the hand made it. Where
	// that takes none, it is heard here again, with the same time
	Heard(at time.Duration, pass bool)
	// Close asks a window that came by itself to close, as by its ×
	Close(slot int)
}

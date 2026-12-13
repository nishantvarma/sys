// Window is a window on a desktop.
type Window interface {
	Events() <-chan Event // closed when the window is

	Draw(pic *image.RGBA)  // shows pic, opaque and the caller's on return
	Hand(on bool)          // whether the pointer is a hand, as on a button
	Point(at image.Point)  // moves the pointer
	Copy(sel, text string) // to tty.Clipboard or tty.Primary
	Paste(sel string)      // asks for its text, which comes as a Key
	Full()                 // turns full screen on or off
	Alert()                // asks the person for a look, as a bell does
}

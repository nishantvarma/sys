type window struct {
	d       *C.Display
	w       C.Window
	letters C.XIC
	copied  sync.Map // the text of each selection, by its atom
	events  chan win.Event

	// what only the caller's calls use (2-asked)
	arrow, hand C.Cursor
	pic         *image.RGBA // the last drawn
	shown       []byte      // and how its points were

	// what only the listener does (3-heard)
	size  image.Point
	long  C.Atom // where a paste too long for one message is coming
	parts string // and what has come of it
}

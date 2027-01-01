type window struct {
	d       *C.Display
	w       C.Window
	root    C.Window // the screen's, as its window manager (Manage), or 0
	letters C.XIC
	copied  sync.Map       // the text of each selection, by its atom
	events  chan win.Event // as the listener hears them
	out     chan win.Event // and as the caller has them (queue)
	// who has the keys, which both goroutines ask and change: has is the
	// slot that Keys says, or 0, and then desk, a window of ours, has
	// them; all is whether each is heard here first, and ours whether X's
	// focus is ours to give (focused). takes is the window in each slot
	// that takes keys, waits the times of what was heard and not answered,
	// the oldest first (holds), and down the buttons that went down on us
	// (pointed). frames are the slots of those that came by themselves
	keys   sync.Mutex
	desk   C.Window
	has    C.Window
	all    bool
	ours   bool
	takes  map[C.Window]C.Window
	waits  []C.Time
	down   int
	frames map[C.Window]frame

	// what only the caller's calls use (2-asked)
	shapes []C.Cursor  // the pointer's, by win.Shape
	pic    *image.RGBA // the last drawn
	shown  []byte      // and how its points were
	sent   *C.uint32_t // room to send them from (put)
	kept   C.Pixmap    // the picture in X
	// slots are all there are, as they were put last, by our window, and
	// made those of them that Slot made (place)
	slots map[C.Window]win.Slot
	made  map[C.Window]bool

	// what only the listener does (3-heard)
	size  image.Point
	from  image.Point // where the window is on the screen
	long  C.Atom      // where a paste too long for one message is coming
	parts string      // and what has come of it
	// at is where X has each slot, and others are the windows of other
	// programs that show there; left is where the pointer left a slot last
	at     map[C.Window]image.Rectangle
	others map[C.Window][]C.Window
	left   C.XCrossingEvent
	// said is what each window that came by itself said last, and old are
	// their numbers, the oldest first
	said map[C.Window]win.Other
	old  []C.long
}

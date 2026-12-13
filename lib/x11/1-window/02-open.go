// Open opens a window of size pixels, till the window manager gives it
// another. Its class, by which a desktop entry knows it, is the program's
// name.
func Open(title string, size image.Point) (win.Window, error) {
	C.XInitThreads()
	d := C.XOpenDisplay(nil)
	if d == nil {
		return nil, errors.New("x11: no display")
	}
	if n := C.XDefaultDepth(d, C.XDefaultScreen(d)); n != 24 {
		return nil, fmt.Errorf("x11: a screen of %d bits, not 24", n)
	}
	C.forgive()
	w := C.XCreateSimpleWindow(d, C.XDefaultRootWindow(d), 0, 0,
		C.uint(size.X), C.uint(size.Y), 0, 0, 0)
	// X need not clear what is drawn whole
	C.XSetWindowBackgroundPixmap(d, w, C.None)
	C.XSelectInput(d, w, C.KeyPressMask|C.ButtonPressMask|
		C.ButtonReleaseMask|C.PointerMotionMask|C.FocusChangeMask|
		C.ExposureMask|C.StructureNotifyMask|C.PropertyChangeMask)
	name := C.CString(title)
	class := C.CString(filepath.Base(os.Args[0]))
	C.Xutf8SetWMProperties(d, w, name, name, nil, 0, nil,
		&C.XWMHints{flags: C.InputHint, input: C.True},
		&C.XClassHint{class, class})
	x := &window{d: d, w: w, letters: C.letters(d, w),
		arrow: C.XCreateFontCursor(d, C.XC_left_ptr),
		hand:  C.XCreateFontCursor(d, C.XC_hand2),
		size:  size, events: make(chan win.Event, 64)}
	closes := x.atom("WM_DELETE_WINDOW")
	C.XSetWMProtocols(d, w, &closes, 1)
	C.XMapWindow(d, w)
	x.events <- win.Event{Size: &size}
	go x.listen()
	return x, nil
}

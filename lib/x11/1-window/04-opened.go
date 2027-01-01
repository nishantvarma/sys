// opened is a window of ours that X does not show yet. Its class, by which a
// desktop entry knows it, is the program's name.
func opened(title string, size image.Point) (*window, error) {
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
	// a window of no size to be seen, for with the keys on ours X gives
	// them to the one in it that the pointer is on
	desk := C.XCreateSimpleWindow(d, w, -1, -1, 1, 1, 0, 0, 0)
	C.XSelectInput(d, desk, C.KeyPressMask)
	C.XMapWindow(d, desk)
	C.XSelectInput(d, w, C.KeyPressMask|C.ButtonPressMask|
		C.ButtonReleaseMask|C.PointerMotionMask|C.FocusChangeMask|
		C.StructureNotifyMask|C.PropertyChangeMask|
		// of a slot, which none but us moves
		C.SubstructureNotifyMask|C.SubstructureRedirectMask)
	// whether X can cut a window is asked now, for show does not wait
	C.XShapeQueryExtension(d, new(C.int), new(C.int))
	name := C.CString(title)
	class := C.CString(filepath.Base(os.Args[0]))
	C.Xutf8SetWMProperties(d, w, name, name, nil, 0, nil,
		&C.XWMHints{flags: C.InputHint, input: C.True},
		&C.XClassHint{class, class})
	x := &window{d: d, w: w, letters: C.letters(d, w), size: size,
		events: make(chan win.Event),
		out:    make(chan win.Event, 64),
		desk:   desk,
		frames: map[C.Window]frame{},
		takes:  map[C.Window]C.Window{},
		slots:  map[C.Window]win.Slot{},
		made:   map[C.Window]bool{},
		at:     map[C.Window]image.Rectangle{},
		others: map[C.Window][]C.Window{},
		said:   map[C.Window]win.Other{}}
	for _, c := range shapes {
		x.shapes = append(x.shapes, C.XCreateFontCursor(d, c))
	}
	closes := x.atom("WM_DELETE_WINDOW")
	C.XSetWMProtocols(d, w, &closes, 1)
	x.catch()
	go x.queue()
	return x, nil
}

// Manage opens the window as the window manager, all over the primary screen
// and under each window that no manager is asked about, a menu say. The others
// come in a slot of their own, first those that are there (scan), and then the
// window's size. Where a manager runs it changes nothing, and says so.
func Manage(title string) (win.Window, error) {
	x, err := opened(title, image.Pt(1, 1))
	if err != nil {
		return nil, err
	}
	root := C.XDefaultRootWindow(x.d)
	C.XSelectInput(x.d, root, C.SubstructureRedirectMask|
		C.SubstructureNotifyMask|C.FocusChangeMask)
	var is C.XWindowAttributes
	C.XGetWindowAttributes(x.d, root, &is)
	if is.your_event_mask == 0 { // X lets one alone have that
		C.XCloseDisplay(x.d)
		return nil, errors.New("another window manager runs")
	}
	C.XRRSelectInput(x.d, root, C.RRScreenChangeNotifyMask|
		C.RRCrtcChangeNotifyMask|C.RROutputChangeNotifyMask)
	C.XDefineCursor(x.d, root, x.shapes[win.Arrow])
	x.root, x.ours = root, true
	x.size = x.covers()
	x.tells()
	go func() {
		x.scan()
		x.listen()
	}()
	return x, nil
}

// Open opens a window of size pixels, till the window manager gives it
// another.
func Open(title string, size image.Point) (win.Window, error) {
	x, err := opened(title, size)
	if err != nil {
		return nil, err
	}
	C.XMapWindow(x.d, x.w)
	go func() {
		x.events <- win.Event{Size: &size}
		x.listen()
	}()
	return x, nil
}

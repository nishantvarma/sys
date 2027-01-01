func newWindow(s *host, w win.Window) (*window, error) {
	const dir = "/usr/share/fonts/truetype/dejavu/"
	t, err := newTypeface(size, cellH, [2]string{
		dir + "DejaVuSansMono.ttf", dir + "DejaVuSansMono-Bold.ttf"})
	v := &window{s: s, w: w, text: t, passed: -1}
	s.newSlot = func(p desk.Place) int { return w.Slot(v.body(p).Size()) }
	s.close = func(slot int) { w.Close(slot) }
	return v, err
}

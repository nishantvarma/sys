func newWindow(s *fr, w win.Window) (*window, error) {
	const dir = "/usr/share/fonts/truetype/dejavu/"
	t, err := newTypeface(size, cellH, [2]string{
		dir + "DejaVuSansMono.ttf", dir + "DejaVuSansMono-Bold.ttf"})
	return &window{s: s, w: w, text: t}, err
}

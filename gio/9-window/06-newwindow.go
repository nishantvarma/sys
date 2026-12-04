func newWindow(s *studio, frame bool) (*window, error) {
	const dir = "/usr/share/fonts/truetype/dejavu/"
	files := []string{dir + "DejaVuSansMono.ttf",
		dir + "DejaVuSansMono-Bold.ttf"}
	t, err := newTypeface(size, files...)
	if err != nil {
		return nil, err
	}
	return &window{s: s, news: s.events, frame: frame, text: t,
		pictures: map[look]paint.ImageOp{},
		drawn:    map[look]paint.ImageOp{}}, nil
}

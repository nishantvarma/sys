// draw is a frame: the news since the last one, as much as had come when
// it began, for a shell that writes without end must not starve the
// frames, and each piece wakes another; then the input, then the picture
func (v *window) draw(gtx layout.Context) (done bool) {
	for range len(v.news) {
		copied, over := v.s.handle(<-v.news)
		if copied != "" {
			gtx.Execute(clipboard.WriteCmd{
				Type: "application/text",
				Data: io.NopCloser(strings.NewReader(copied)),
			})
		}
		done = done || over
	}
	v.input(gtx)

	all := image.Rectangle{Max: gtx.Constraints.Max}
	fill(gtx, all, hex(palette.Back))
	event.Op(gtx.Ops, &v.tag)
	if !v.focused {
		gtx.Execute(key.FocusCmd{Tag: &v.tag})
		v.focused = true
	}
	cw := v.text.cell

	v.hits, v.bars = v.hits[:0], v.bars[:0]
	slots := v.s.frame
	if v.s.hidden {
		panel := func(s slot) bool { return s.Name == v.s.panel }
		slots = slices.DeleteFunc(slices.Clone(slots), panel)
	}
	switch {
	case v.help:
		for y, k := range keyRows() {
			v.line(gtx, k, image.Pt(0, y*gtx.Dp(cellH)))
		}
	case v.s.zoomed:
		v.slot(gtx, v.s.order[v.s.eye].name, all, cw)
	default:
		v.lay(gtx, slots, all, true, cw)
	}
	if p := v.s.order[v.s.eye]; p != v.eyed {
		if v.eyed != nil { // the first frame has the eye where it is
			v.warp(p, cw, gtx.Dp(cellH))
		}
		v.was, v.eyed = v.eyed, p
	}
	v.pictures, v.drawn = v.drawn, v.pictures
	clear(v.drawn)
	return
}

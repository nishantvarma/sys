// paint draws the frame's slots, or the eye's alone, or in their place the
// frame's keys.
func (v *window) paint() {
	on, all := v.pic, v.pic.Rect
	fill(on, all, hex(palette.Back))
	v.hits, v.bars = v.hits[:0], v.bars[:0]
	switch {
	case v.help:
		for y, k := range keyRows() {
			v.line(on, k, image.Pt(0, y*cellH))
		}
	case v.s.zoomed:
		v.slot(on, v.s.order[v.s.eye].name, all)
	default:
		v.lay(on, slices.DeleteFunc(slices.Clone(v.s.frame),
			func(r tabs.Room) bool {
				return v.s.hidden && r.Panel
			}), all, true)
	}
}

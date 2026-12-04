// pressedAt is a press at a point: the eye goes to the pane there, and
// the press to its row, or to its text's line and rune
func (v *window) pressedAt(at image.Point, cw, h int) {
	for _, b := range v.bars {
		if !at.In(b.area) {
			continue
		}
		x := (at.X - b.area.Min.X) / cw
		for _, c := range b.chips {
			if c.From <= x && x < c.To {
				v.turned(b.slot, c.Name)
			}
		}
		return
	}
	for _, x := range v.hits {
		if !at.In(x.area) {
			continue
		}
		v.s.focusOn(x.p)
		cx, cy := (at.X-x.area.Min.X)/cw, (at.Y-x.area.Min.Y)/h
		switch {
		case x.p.isText() && cy == x.p.high-1:
			if name := x.p.modeWord(cx); name != "" {
				x.p.key(name, "")
			}
		case x.p.isText():
			x.p.click(x.p.spot(cx, cy))
		default:
			x.p.click(x.p.v.At(cx, cy), 0)
		}
	}
}

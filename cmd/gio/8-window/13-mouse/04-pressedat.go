// pressedAt is a press at a point. On a slot's bar it turns the tabs by the
// word under it (turned), after the words given: close, for a middle press.
// On a pane, the eye goes to the pane, and a left press to its text's line and
// rune, to the mode on its status line (modeWord), or to its view (press).
func (v *window) pressedAt(at image.Point, words ...string) {
	for _, b := range v.bars {
		if !at.In(b.area) {
			continue
		}
		x := (at.X - b.area.Min.X) / v.text.cell
		for _, c := range b.chips {
			if c.From <= x && x < c.To {
				v.turned(b.slot, append(words, c.Name)...)
			}
		}
		return
	}
	p, x, y, ok := v.under(at)
	if !ok {
		return
	}
	v.s.focusOn(p)
	switch {
	case p.isText() && y == p.high-1:
		if name := p.modeWord(x); name != "" {
			p.key(name, "")
		}
	case p.isText():
		p.click(p.spot(x, y))
	default:
		p.press(tty.MLeft, x, y)
	}
}

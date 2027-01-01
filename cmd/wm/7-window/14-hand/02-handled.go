// handled is whether the mouse is the hand's. It takes what a button goes down
// on (taken), and gives that group the eye, on top, but has no use for the
// middle one. Out of its slip it is a drag, and the screen follows the
// pointer, once a picture (draw), as if the text said so already, which it
// does once the button is up. A press that stayed where it was is a click.
func (v *window) handled(m win.Mouse, down int) bool {
	h := v.hand
	if h == nil {
		if down == 1 || down == 3 {
			h = v.taken(down)
		}
		if h == nil {
			return false
		}
		nth := v.clicks.Press(v.at.X/v.text.cell, v.at.Y/cellH,
			time.Time{}.Add(m.Time))
		if nth == tty.KDouble && h.twice != nil {
			h.click = h.twice
		}
		v.hand, v.sweeps = h, false
		v.s.front(v.s.on(h.run))
		return true
	}
	h.by, v.s.hand = v.letters(v.at.Sub(h.from)), nil
	h.lifts, h.into = desk.Run{}, desk.Run{}
	if !v.at.In(h.slip) && h.by != (image.Point{}) {
		h.slip, h.moved, v.s.hand = image.Rectangle{}, true, h.does
	}
	if v.buttons != 0 {
		return true
	}
	does := v.s.hand
	v.hand, v.s.hand = nil, nil
	switch {
	case does != nil:
		r, _ := v.s.edit(does)
		v.s.front(v.s.on(r))
	case h.moved: // it was brought back
		v.s.follow()
	case h.click != nil:
		h.click(v)
		v.clicked = true
	}
	return true
}

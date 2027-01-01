// take does an event: a key, typed text or a paste to the bottom row where
// that asks a line, or else to the program with the eye, or the mouse. A new
// size is a new picture to draw, and a new room.
func (v *window) take(e win.Event) {
	p, k := cmp.Or(v.bottom, v.s.eye), e.Key
	switch {
	case e.Size != nil:
		v.pic = image.NewRGBA(image.Rectangle{Max: *e.Size})
		v.s.w, v.s.h = e.Size.X/v.text.cell, e.Size.Y/cellH
		v.s.follow()
		return
	case e.Filled != nil:
		v.s.filled(*e.Filled)
		return
	case e.Asked != nil:
		v.s.asked(*e.Asked)
		return
	case e.Mouse != nil:
		v.moved = time.Now()
		if e.Mouse.Buttons&^v.buttons != 0 { // of a move X holds none
			v.heard = e.Mouse.Time
		}
		v.pointed(*e.Mouse)
		return
	}
	if k.Time > 0 {
		v.heard, v.s.notice = k.Time, ""
	}
	if v.s.window(p) != nil { // it has the keys, or takes none
		p, v.sweeps = nobody(), false // ` n waits for a drag alone
	}
	switch {
	case k.Name == tty.KFocus, k.Name == tty.KBlur:
		v.away = k.Name == tty.KBlur
	case k.Name == tty.KPaste:
		p.pasteLive(k.Text)
	case k.Name == "" && !k.Ctrl && !k.Alt:
		v.selected = nil
		for _, r := range k.Text {
			v.letter(p, r)
		}
	default:
		v.stroke(p, *k)
	}
	v.struck = time.Now()
}

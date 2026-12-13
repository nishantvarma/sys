// take does an event: a key, typed text or a paste to the pane with the eye,
// or the mouse. A new size is a new picture to draw.
func (v *window) take(e win.Event) {
	p, k := v.s.order[v.s.eye], e.Key
	switch {
	case e.Size != nil:
		v.pic = image.NewRGBA(image.Rectangle{Max: *e.Size})
		return
	case e.Mouse != nil:
		v.moved = time.Now()
		v.pointed(*e.Mouse)
		return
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

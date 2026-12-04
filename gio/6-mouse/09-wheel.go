// wheel is the wheel turned, dy past 0 down, at time at: a text's cursor
// three lines, as on the terminal, and the view's cursor a row, a notch
// at a time (notch).
func (p *pane) wheel(dy float32, at time.Duration) {
	if !p.notch(dy, at) {
		return
	}
	name := tty.KDown
	if dy < 0 {
		name = tty.KUp
	}
	if p.isText() {
		for range 3 {
			p.key(name, "")
		}
		return
	}
	if ev, theirs := p.v.Handle(tty.Key{Name: name}); theirs {
		p.send("key", ev)
	}
}

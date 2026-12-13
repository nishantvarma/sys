// wheel is the wheel turned at time at, down when dy is past 0. It moves a
// text's cursor three lines and a view's cursor a row, once per notch (notch).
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

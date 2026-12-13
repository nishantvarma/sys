// wheel is the wheel turned at time at, down when dy is past 0. At each notch
// (notch) it presses the down or up key, three times on a text and once on a
// view.
func (p *pane) wheel(dy float32, at time.Duration) {
	if !p.notch(dy, at) {
		return
	}
	name, n := tty.KDown, 1
	if dy < 0 {
		name = tty.KUp
	}
	if p.isText() {
		n = 3
	}
	for range n {
		p.pressed(name)
	}
}

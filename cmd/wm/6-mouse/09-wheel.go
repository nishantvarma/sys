// wheel is a notch of the wheel, as the key it is named for, up or down: three
// times on a text and once on a view.
func (p *program) wheel(name string) {
	n := 1
	if p.isText() {
		n = 3
	}
	for range n {
		p.pressed(name)
	}
}

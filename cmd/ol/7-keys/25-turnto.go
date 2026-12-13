// turnTo shows the lens at place i of lenses in place of this one, which Tab
// then comes back to.
func (l *lensing) turnTo(i int) {
	l.last, l.lens, l.fixed = l.lens, i, false
}

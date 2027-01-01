// cut takes line l out of a list, and all that stands under it.
func (d *Desk) cut(in, l *Line) {
	d.all = slices.DeleteFunc(d.all, l.holds)
	in.Kids = slices.DeleteFunc(in.Kids, l.holds)
}

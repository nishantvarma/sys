// reshape gives a group a shape, or takes it off. It goes on the line that
// says it now. The desk's first line is made for it, and a group that is its
// own text has that written beside it, for a name with a shape and nothing
// else names a shape.
func (d *Desk) reshape(l *Line, shape string) {
	by := l.shaped()
	switch {
	case by != l && shape == "":
		d.cut(l, by)
		return
	case by == &d.Line:
		by = &Line{said: d.said}
		d.Kids = slices.Insert(d.Kids, 0, by)
		d.all = slices.Insert(d.all, 0, by)
	case by == l && l.says() == l.Name:
		l.Text = l.Name
		if shape == "" && len(l.List()) == 0 {
			l.Text = ""
		}
	}
	by.Shape = shape
}

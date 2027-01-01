// Come puts a group on the desk as its last line, for what runs already, by a
// name that means nothing there yet, no program either, and no shape: this, or
// the first of name.2 and on. It shows, but not where it is to be away, or
// where the tab that had the eye last would go for it, or be full no more
// (spares).
func (d *Desk) Come(name, text string, away bool) Run {
	l, s := &Line{Name: name, Mark: "-", Text: text}, d.tree()
	runs := func(k *Spot) bool {
		program, _, _ := strings.Cut(k.Run.Text, " ")
		return program == l.Name
	}
	for i := 2; s.find("%"+l.Name) != nil || d.called(l.Name) != nil ||
		slices.ContainsFunc(s.tabs(), runs); i++ {
		l.Name = name + "." + strconv.Itoa(i)
	}
	d.append(&d.Line, l)
	n := d.tree().kid(l.Name)
	if away {
		return n.Run
	}
	d.spares(func() {
		if d.show(n, false) != nil { // no room to lay it
			l.Mark = "-"
		}
	})
	return n.Run
}

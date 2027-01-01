// New puts a new group on the desk, and says what runs for it: at a place, on
// top of the others, as the last line, or with none as the first, to be
// poured. By its text it is called where the name is taken. With no name it is
// a terminal, called by the first number that is free.
func (d *Desk) New(name, text string, at *Place) Run {
	s, all := d.tree(), d.List()
	l := &Line{Name: name, At: at, Text: text}
	if name == "" {
		l.Name, l.Text = s.Free(""), "$SHELL"
	} else if s.Free(name) != name {
		l.Name = text
	}
	if at != nil || len(all) == 0 {
		d.append(&d.Line, l)
	} else {
		d.Kids = slices.Insert(d.Kids, 0, l)
		d.all = slices.Insert(d.all, slices.Index(d.all, all[0]), l)
	}
	return d.run(l.Name, l, l)
}

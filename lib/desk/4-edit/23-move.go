// move puts a tab at the end of group g, and shows it there; or on the desk,
// at a place. Where its name is taken it is fm.2, or for a number the next.
// What g ran itself, with no tabs, is the first of them.
func (d *Desk) move(n, g *Spot, at *Place) (Run, error) {
	l, to, text := n.Line, g.Line, g.Line.says()
	if g.Kids == nil || n.Holds(g.Run) {
		return n.Run, fmt.Errorf("%s is no group for %s", to.Name,
			l.Name)
	}
	if len(to.List()) == 0 && d.sentence(text) {
		d.append(to, &Line{Name: to.Name, Text: to.Text})
		text = ""
	}
	to.Text = text // for with a name under it, its own is no address
	d.drop(n, to)
	if now := d.tree().of(g.Run.Path()); now.kid(l.Name) != nil {
		name := l.Name
		if _, err := strconv.Atoi(name); err == nil {
			name = ""
		}
		l.Text, l.Name = l.says(), now.Free(name)
	}
	d.append(to, l)
	l.Mark, l.At = "", at
	return d.Do("go", "", Run{Group: g.Run.Path(), Name: l.Name})
}

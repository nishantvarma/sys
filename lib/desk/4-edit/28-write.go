// Write has the tab or the group of a path say what a line does, as the text
// is read; or where there is none, a new group, the last on the desk, that has
// a terminal.
func (d *Desk) Write(path, line string) (Run, error) {
	g := d.tree().For(Run{Group: path})
	l := g.Line
	if g.In == nil {
		l = &Line{}
		d.append(g.Line, l)
		d.append(l, &Line{Name: "1", Text: "$SHELL"})
	}
	was, now := l.Name, readLine(l.in+strings.TrimSpace(line))
	now.Kids, now.raw, now.was = l.Kids, l.raw, l.was
	if *l = *now; l.Name == "" || l.isShape() {
		return g.Run, fmt.Errorf("%q is no group", line)
	}
	if g.In != nil {
		g.In.Line.rename(was, l.Name)
		return g.Run, nil
	}
	if err := d.reads(); err != nil {
		return g.Run, err
	}
	return d.Do("go", "", Run{Group: l.Name, Name: "1"})
}

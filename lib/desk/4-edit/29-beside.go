// Beside puts a new terminal in the group of a run, after all that this shows,
// op between them, and says what runs for it.
func (d *Desk) Beside(on Run, op string) (r Run, err error) {
	g := d.tree().For(on).group()
	if g.In == nil {
		return r, errors.New("no group there")
	}
	if err := d.inside(g.desk(), d.Room); err != nil {
		return r, err
	}
	shape, l := "", &Line{Name: g.Free(""), Text: "$SHELL"}
	for _, w := range g.Shape.words() {
		for _, k := range w.Show {
			shape += k.Line.Name + op
		}
	}
	g.Line.Text = g.Line.says() // for with a name its own is no text
	d.append(g.Line, l)
	r = d.run(g.Run.Path(), g.Line, l)
	_, err = d.Do("show", shape+l.Name, r)
	return r, err
}

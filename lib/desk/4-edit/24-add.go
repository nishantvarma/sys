// Add puts a new tab on the desk that is away, for it runs and does not show
// yet, and says what runs for it. With no text it is a terminal. It goes to a
// group that has one: of those that it is said in the innermost, or else that
// of the tab which had the eye last, or else the first. Where none has it goes
// to a new group, shell, which is away in its stead. The text may begin with
// what the tab is called, %build, or %sys/, a new group for it.
func (d *Desk) Add(text string, from Run) Run {
	s := d.tree()
	var all []*Spot
	for _, r := range append([]Run{from}, d.Eyed...) {
		all = append(all, s.For(r).around()...)
	}
	name := ""
	if is, ok := strings.CutPrefix(text, "%"); ok {
		name, text, _ = strings.Cut(is, " ")
	}
	group, new := strings.CutSuffix(name, "/")
	l := &Line{Mark: "-", Text: cmp.Or(strings.TrimSpace(text), "$SHELL")}
	for _, g := range append(all, s.All()...) {
		if !new && slices.ContainsFunc(g.Kids, func(k *Spot) bool {
			return k.Kids == nil && k.Line != g.Line &&
				Terminal(k.Run.Text)
		}) {
			l.Name = g.Free(name)
			d.append(g.Line, l)
			return d.run(g.Run.Path(), g.Line, l)
		}
	}
	in := &Line{Name: s.Free("shell"), Mark: "-"}
	if new {
		in.Name, name = s.Free(group), ""
	}
	d.append(&d.Line, in)
	l.Name, l.Mark = cmp.Or(name, "1"), ""
	d.append(in, l)
	return d.run(in.Name, in, l)
}

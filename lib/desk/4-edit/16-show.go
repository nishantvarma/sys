// show brings a spot to where it is seen, and before that the group that it is
// in. One that is away comes back, and another that is full makes room. On the
// desk, and where the shape of the group has a +, those that have its place
// are put away for it (By), one by one till it shows, the last as Used has
// them first. Any other shape is its name then, where it does not show or is
// to be alone; and where that was one name, that went for this. So By is a
// chain of what showed before, and this leaves its old place there, but for
// one that was put away since.
func (d *Desk) show(n *Spot, alone bool) error {
	in, l, desk, path := n.In, n.Line, n.In.In == nil, n.Run.Path()
	if !desk {
		if err := d.show(in, false); err != nil {
			return err
		}
	}
	for _, by := range in.Kids {
		if by.Run.Path() != d.By[path] || by.Line.Mark == "-" {
			continue
		}
		for _, k := range in.Kids {
			if was := k.Run.Path(); d.By[was] == path {
				d.By[was] = d.By[path]
			}
		}
	}
	delete(d.By, path)
	for _, k := range in.Line.List() {
		if k == l && k.Mark == "-" || k != l && k.Mark == "+" {
			k.Mark = ""
		}
	}
	for {
		if err := d.inside(n.desk(), d.Room); err != nil {
			return err
		}
		words := in.Shape.words()
		stays := desk || slices.ContainsFunc(words, (*Part).many)
		if n.Shows() && (stays || !alone) {
			return nil
		}
		var there []*Spot
		for _, w := range words {
			if stays && slices.Contains(w.Turn, n) {
				there = d.Used(w.Show)
			}
		}
		if there == nil {
			k := in.kid(in.Shape.Word)
			if k != nil && k != n && k.Line.Mark != "-" {
				d.By[k.Run.Path()] = path
			}
			name := l.Name
			if l == in.Line { // what it is itself needs none
				name = ""
			}
			return d.pose(in, &Part{Word: name})
		}
		goes := there[len(there)-1]
		goes.Line.Mark = "-"
		d.By[goes.Run.Path()] = path
	}
}

// loose has groups on the desk lie where they stand, over the others, or where
// any does so has all go back among these. A tab is a group there then, where
// it stood beside another, or else where its group did.
func (d *Desk) loose(all ...*Spot) (Run, error) {
	n, back := all[0], slices.ContainsFunc(all, func(k *Spot) bool {
		return k.Line.At != nil
	})
	if err := d.inside(n.desk(), d.Room); err != nil {
		return n.Run, err
	}
	of := n
	if n.In.In != nil {
		of = n.In
	}
	switch {
	case !back && d.Room == anywhere:
		return n.Run, errors.New("no window shows the desk")
	case !back && len(all) == 1 &&
		!slices.Contains(n.desk().Shown(), of.Shown()[0]):
		return n.Run, fmt.Errorf("%s does not show", of.Line.Name)
	case of != n && n.Shows() && len(of.Shown()) > 1:
		return d.move(n, n.desk(), d.aside(n.Line, n.At))
	case of != n:
		return d.move(n, n.desk(), d.aside(n.Line, of.At))
	}
	for _, k := range all {
		if k.Line.At = nil; !back && k.Shows() {
			k.Line.At = d.aside(k.Line, k.At)
		}
	}
	return n.Run, nil
}

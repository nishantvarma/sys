// mark puts a mark on all of these, or where all have it takes it off. If they
// are back then, or full, the first shows.
func (d *Desk) mark(mark string, all ...*Spot) error {
	off := !slices.ContainsFunc(all, func(k *Spot) bool {
		return k.Line.Mark != mark
	})
	for _, k := range all {
		if k.Line.Mark = mark; off {
			k.Line.Mark = ""
		}
		delete(d.By, k.Run.Path())
	}
	if off == (mark == "-") {
		return d.show(all[0], false)
	}
	return nil
}

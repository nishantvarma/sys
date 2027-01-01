// drop takes a tab or a group out. A group goes with the last of its tabs, but
// not the one that it goes to, to. What gave way to this is back (back).
func (d *Desk) drop(n *Spot, to *Line) {
	in := n.In
	for in.In != nil && in.Line != to && in.Line.Text == "" &&
		len(in.Line.List()) == 1 {
		n, in = in, in.In
	}
	is := d.back(n)
	d.cut(in.Line, n.Line)
	in.Line.rename(n.Line.Name, is)
}

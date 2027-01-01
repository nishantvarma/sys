// run is what runs for a name n of a group g, or for the group itself, at path
// in: a sentence as it stands, and for an address click, which goes there. But
// a group that is an address runs nothing itself, and shows what its kind
// says; and one of names has no text, nor then has its run. To a terminal the
// group is nothing.
func (d *Desk) run(in string, g, n *Line) Run {
	r, says := Run{Group: in, Text: n.says()}, g.says()
	if n != g {
		r.Name = n.Name
	}
	if says != "" && !d.sentence(says) && !Terminal(r.Text) {
		path, at := address(says)
		r.Of = path + at
	}
	switch {
	case d.sentence(r.Text):
	case n == g:
		r.Text = ""
	default:
		r.Text = Quoted("click", r.Text)
	}
	return r
}

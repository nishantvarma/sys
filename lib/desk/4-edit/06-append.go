// append puts a line at the end of a list, under what the last of it has, and
// under the line what stands there.
func (d *Desk) append(in, l *Line) {
	l.in = ""
	if in != &d.Line {
		l.in = in.in + "  "
	}
	last := in
	if n := len(in.Kids); n > 0 {
		last = in.Kids[n-1]
		l.in = last.in
	}
	for n := len(last.Kids); n > 0; n = len(last.Kids) {
		last = last.Kids[n-1]
	}
	in.Kids = append(in.Kids, l)
	d.all = slices.Insert(d.all, slices.Index(d.all, last)+1, l)
	kids := l.Kids
	l.Kids = nil
	for _, k := range kids {
		d.append(l, k)
	}
}

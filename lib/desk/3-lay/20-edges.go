// edges are those of part in, and of what is in it, of the shape p that a
// group is poured into. To move one writes that shape on the text.
func (d *Desk) edges(s *Spot, p, in *Part) (out []Edge) {
	kids := in.open()
	for i, k := range kids {
		if i+1 < len(kids) {
			mid := k.At
			at, size := mid.along(in.Op)
			next, _ := kids[i+1].At.along(in.Op)
			*at, *size = (*at+*size+*next)/2, 1
			out = append(out, Edge{mid, in.Op, func(n int) {
				in.size(i, n)
				d.reshape(s.Line, p.String())
			}})
		}
		out = append(out, d.edges(s, p, k)...)
	}
	return out
}

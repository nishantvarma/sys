// linked is rs with each link in a run of no kind made an address, whose
// To is where it points, for a view to open as o opens one
// (`sh/c:/https/`). Markdown's link shows its text; a web address shows
// itself.
func linked(rs []*tree.Node) []*tree.Node {
	var out []*tree.Node
	for _, r := range rs {
		if r.Kind != "" {
			out = append(out, r)
			continue
		}
		at := 0
		for _, m := range tree.Link.FindAllStringSubmatchIndex(
			r.Text, -1) {
			if m[0] > at {
				out = append(out,
					&tree.Node{Text: r.Text[at:m[0]]})
			}
			a := r.Text[m[0]:m[1]]
			n := &tree.Node{Kind: "addr", Text: a, To: a}
			if m[2] >= 0 {
				n.Text = r.Text[m[2]:m[3]]
				n.To = r.Text[m[4]:m[5]]
			}
			out = append(out, n)
			at = m[1]
		}
		if at < len(r.Text) {
			out = append(out, &tree.Node{Text: r.Text[at:]})
		}
	}
	return out
}

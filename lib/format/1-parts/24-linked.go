// linked is rs with each link in a run of no kind made an address, whose
// To is where it points, for a view to open as o opens one
// (`sh/c:/https/`). Markdown's link shows its text; a web address shows
// itself.
func linked(rs []*outline.Node) []*outline.Node {
	var out []*outline.Node
	for _, r := range rs {
		if r.Kind != "" {
			out = append(out, r)
			continue
		}
		at := 0
		for _, m := range outline.Link.FindAllStringSubmatchIndex(
			r.Text, -1) {
			if m[0] > at {
				out = append(out,
					&outline.Node{Text: r.Text[at:m[0]]})
			}
			a := r.Text[m[0]:m[1]]
			n := &outline.Node{Kind: "addr", Text: a, To: a}
			if m[2] >= 0 {
				n.Text = r.Text[m[2]:m[3]]
				n.To = r.Text[m[4]:m[5]]
			}
			out = append(out, n)
			at = m[1]
		}
		if at < len(r.Text) {
			out = append(out, &outline.Node{Text: r.Text[at:]})
		}
	}
	return out
}

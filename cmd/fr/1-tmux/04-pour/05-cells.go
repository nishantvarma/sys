// cells is a part of a desk's shape as tmux writes a layout, and the groups in
// the order that it has them: a cell for each place, those beside one another
// in {}, and those above one another in []. The places of a + are joined as
// what stands beside it, by op.
func cells(p *desk.Part, op string) (at string, in []*desk.Spot) {
	var all []string
	if p.Kids == nil {
		in = p.Show
		for _, r := range p.Ats {
			all = append(all, cell(r)+",0")
		}
	} else {
		op = p.Op
	}
	for _, k := range p.Kids {
		if at, on := cells(k, op); at != "" {
			all, in = append(all, at), append(in, on...)
		}
	}
	at = strings.Join(all, ",")
	switch {
	case len(all) < 2:
		return at, in
	case op == "/":
		return cell(p.At) + "[" + at + "]", in
	}
	return cell(p.At) + "{" + at + "}", in
}

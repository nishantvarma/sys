// stretches are the runs of a note's lines that its parts ps each read as
// one text, which Reflow may refill: a paragraph's, an item's or a step's,
// and a row's past its name. Each runs from the line its part starts on to
// the next line a part starts on, less the blank lines at its end.
func stretches(lines []string, ps []*tree.Node) []stretch {
	var starts []int
	var out []stretch
	var walk func(ns []*tree.Node, up *tree.Node)
	walk = func(ns []*tree.Node, up *tree.Node) {
		for _, p := range ns {
			_, l := tree.Address(p.ID)
			starts = append(starts, l)
			if prose(p, up) {
				out = append(out, stretch{p.Kind, l, 0})
			}
			walk(p.Kids, p)
		}
	}
	walk(ps, nil)
	slices.Sort(starts)
	for i, s := range out {
		end := len(lines) + 1
		j, _ := slices.BinarySearch(starts, s.first+1)
		if j < len(starts) {
			end = starts[j]
		}
		for end > s.first+1 && strings.TrimSpace(lines[end-2]) == "" {
			end--
		}
		out[i].end = end
	}
	return out
}

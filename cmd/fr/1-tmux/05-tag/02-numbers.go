// numbers are those of the names on a group's tag that take a press there, by
// their paths: a sign has its own, and the first five others have 2 to 6. A
// group of names has no text of its own, and so no number.
func numbers(d *desk.Desk, g *desk.Spot) map[string]int {
	all, next, l := map[string]int{}, 2, g.Line
	whole := *g
	whole.At.W = 9999
	for _, w := range d.Tag(&whole, l.Name) {
		n, sign := signs[w.Run.Text]
		switch path := w.Run.Path(); {
		case sign:
			all[path] = n
		case w.Run.Is(g.Run) && l.Text == "" && len(l.List()) > 0:
		case next < 7:
			all[path], next = next, next+1
		}
	}
	return all
}

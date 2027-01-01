// floor is the least that any p has: a letter, or a row, where op puts it over
// others, and a group has one for its tag as well.
func (p *Part) floor(op string) int {
	if op == "/" && slices.ContainsFunc(p.words(), func(w *Part) bool {
		return w.Show != nil && w.Show[0].Kids != nil
	}) {
		return 2
	}
	return 1
}

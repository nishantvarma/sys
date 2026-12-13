// Runes is the picture in a terminal's cells, a line a row, from the same
// layout the page draws. A box is drawn round, its border in its outer
// cells, as the page's runs through their middle. A message is a line of
// │ or ─ from the side of one box to the other's: ┬ ┴ ├ ┤ where it leaves
// a border, ▼ ▲ ▶ ◀ where it arrives, bent once at the middle where the
// two boxes do not line up; what it carries stands beside it.
func (f *Picture) Runes() []string {
	g := f.drawing()
	for _, m := range f.arrows {
		m.runesSaid(g)
	}
	return g.lines()
}

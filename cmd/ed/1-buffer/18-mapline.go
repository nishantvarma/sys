// mapLine replaces row l with f's result. f gets a copy, so the row
// history holds stays as it was: the rule that runes are never written in
// place is kept here, not at each caller.
func (b *buffer) mapLine(l int, f func([]rune) []rune) {
	b.lines[l] = f(slices.Clone(b.lines[l]))
	b.dirty = true
}

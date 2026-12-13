// take selects the lines an address names, where it names several.
func (e *editor) take(at string) {
	_, from, to := outline.Lines(at)
	if to == from {
		return
	}
	first, last := min(from-1, e.b.last()), min(to-1, e.b.last())
	e.place(pos{first, 0})
	e.selectLines(first, last)
}

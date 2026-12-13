// Lines is the screen as Draw left it, for a host that is no terminal and
// draws it itself, as the window does: h lines (In), the bottom line last,
// each the runs it is drawn in. At says where a click falls.
func (v *Term) Lines() [][]Run {
	var out [][]Run
	for _, l := range v.page(v.status) {
		out = append(out, l.ink.runs)
	}
	return out
}

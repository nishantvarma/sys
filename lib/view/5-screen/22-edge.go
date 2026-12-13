// edge is what stands in the cursor row's margin: ▌ in an outline; in a list a
// blank, for the lit row says enough.
func (v *Term) edge() string {
	if v.isOutline() {
		return "▌"
	}
	return " "
}

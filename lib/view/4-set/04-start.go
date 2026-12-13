// start begins a line at column in; its first column is the edge lit lights.
func (t *setter) start(in int) *ink {
	return (&ink{}).add(" ", palette.Accent, "", false).pad(in, "")
}

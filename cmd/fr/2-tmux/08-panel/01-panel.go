// panel is the slot of the frame's terminals, or "" for a frame with none.
func (w window) panel() string {
	return w.option("@fr-panel")
}

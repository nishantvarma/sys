// Reversed is whether the program asked for the screen in reverse,
// DECSCNM: the host's foreground and background trade places.
func (t *Term) Reversed() bool {
	return t.mode&modereverse != 0
}

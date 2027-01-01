// Other is whether the program draws on the other screen, as one that fills it
// does, vi say.
func (t *Term) Other() bool {
	return t.mode&modealtscreen != 0
}

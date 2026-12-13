// screen is the index of the screen shown, into saved: 0 the main one,
// 1 the other.
func (t *Term) screen() int {
	if t.mode&modealtscreen != 0 {
		return 1
	}
	return 0
}

// ends are the arrow's boxes, the one in the lower rank first, and how many
// ranks part them at least: a word needs one to stand in.
func (a *arrow) ends() (up, low *box, far int) {
	up, low, far = a.from, a.to, 1
	if a.back {
		up, low = low, up
	}
	if a.word != "" {
		far = 2
	}
	return up, low, far
}

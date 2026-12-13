// Ask reads a line at the bottom of the terminal. It offers no completion. The
// screen is shown first, for the light may have moved since the last draw, in
// a burst of keys. A view with no terminal has no line to ask on, and gives
// none.
func (v *Term) Ask(prompt, def string) (string, bool) {
	if v.t == nil {
		return "", false
	}
	v.show(v.status)
	return tty.ReadLine(v.t, prompt, def)
}

// Ask reads a line at the bottom of the whole terminal, for a region's view
// too, until studio hosts the slots (`doc/todo/04-studio/02-slots`). It offers
// no completion. A view with no terminal has no line to ask on, and gives
// none.
func (v *Term) Ask(prompt, def string) (string, bool) {
	if v.t == nil {
		return "", false
	}
	return tty.ReadLine(v.t, prompt, nil, def)
}

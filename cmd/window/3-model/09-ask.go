// ask asks a line on the last row, def in it to edit, and told hears the
// answer, or "" and false when it is given up.
func (a *app) ask(prompt, def string, told func(text string, ok bool)) {
	a.asking, a.told = true, told
	a.prompt, a.answer, a.at = prompt, def, len([]rune(def))
}

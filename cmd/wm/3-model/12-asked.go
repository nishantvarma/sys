// asked is the prompt as drawn over a program's last line, the caret a beam on
// the cell it stands before, as insert's cursor is drawn (cell): a rune of its
// own would push the text after it a cell on.
func (a *app) asked() *strip {
	r := []rune(a.answer)
	return (&strip{}).add(" "+a.prompt+string(r[:a.at]), "", "", false).
		put(run{text: string(r[a.at:]) + " ", cur: beam})
}

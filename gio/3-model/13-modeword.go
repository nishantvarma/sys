// modeWord is the key a press on a text's status line is, at column x
// from 0: on the mode, its first word, esc out of insert and i into it,
// as on the terminal (`ed/4-view/24-modeword.go`); "" elsewhere
func (a *app) modeWord(x int) string {
	if len(a.state) == 0 || x > len(a.state[0]) {
		return ""
	}
	if a.state[0] == "insert" {
		return tty.KEsc
	}
	return "i"
}

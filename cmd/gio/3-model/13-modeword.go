// modeWord is the key that a press at column x, from 0, of a text's status
// line stands for: on the mode, esc out of insert and i into it, as on the
// terminal (`cmd/ed/4-view/24-modeword.go`); "" elsewhere.
func (a *app) modeWord(x int) string {
	if len(a.state) == 0 || x > len(a.state[0]) {
		return ""
	}
	if a.state[0] == "insert" {
		return tty.KEsc
	}
	return "i"
}

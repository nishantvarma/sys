// modeWord is the key that a press at column x, from 0, of a text's status
// line stands for: on the mode, esc out of insert and i into it, as on the
// terminal (`cmd/ed/4-view/19-mouse/02-modeword.go`); "" elsewhere.
func (a *app) modeWord(x int) string {
	switch mode := a.mode(); {
	case mode == "" || x > len(mode):
		return ""
	case mode == "insert":
		return tty.KEsc
	}
	return "i"
}

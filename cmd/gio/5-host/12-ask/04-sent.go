// sent pastes text into a pane, and a line's end that it closes on is enter,
// as fr type does in tmux (`cmd/fr/3-verbs/09-type/02-typed.go`). To a program
// that talks every text is a line, so it runs, laid out as the program takes
// it (prompt.Typed). It is false for a pane that takes no text, or whose
// program ended.
func (p *pane) sent(text string) bool {
	text, enter := strings.CutSuffix(text, "\n")
	if p.talks {
		text, enter = prompt.Typed(p.running(), text), true
	}
	p.idle = false
	switch {
	case p.gone || !p.paste(text):
		return false
	case !enter:
	case p.term != nil:
		p.term.Key(vt.Enter, 0)
	default:
		p.pressed(tty.KEnter)
	}
	return true
}

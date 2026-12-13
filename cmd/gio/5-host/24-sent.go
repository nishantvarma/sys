// sent pastes text into a pane and presses enter there, as studio send does in
// tmux (`cmd/studio/3-verbs/04-sendverb.go`). It is false for a pane that
// takes no text, or whose program ended.
func (p *pane) sent(text string) bool {
	switch {
	case p.gone || !p.paste(text):
		return false
	case p.term != nil:
		p.term.Key(vt.Enter, 0)
	default:
		p.pressed(tty.KEnter)
	}
	return true
}

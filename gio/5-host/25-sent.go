// sent pastes text into a pane and presses enter there, as studio send
// does in tmux (`studio/5-verbs/06-sendverb.go`): a program writes to
// the shell, or to any slot, by name. false for a pane that takes none,
// a view's, or one whose program ended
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

// chorded does what the text r typed after ` says, as tmux does under
// that prefix, a frame's tabs standing for tmux's windows
// (`studio/cheatsheet:/the prefix/`): c opens a terminal in the panel,
// o gives the eye to the next pane, t hides the panel or shows it, x
// closes the terminal with the eye, ! leaves the tab with the eye
// alone in its slot, as tmux breaks a pane away, " and % open a
// terminal under the one the panel shows, or beside it, as tmux splits
// a pane, a digit shows the tab at that place of the slot with the eye,
// ; gives the eye back to the pane that had it before, as tmux's last
// pane does, and ? shows these keys (frameKeys); any other nothing. The
// arrows and Tab, which are no text, are input's: the pane that way
// (toward), and the terminal shown before (last)
func (v *window) chorded(r rune) {
	slot := v.s.order[v.s.eye].name
	switch {
	case r == 'c':
		v.turned(slot, "new")
	case r == 'o':
		v.s.focus(v.s.eye + 1)
	case r == 't':
		v.s.hide(!v.s.hidden)
	case r == 'x' && slot == v.s.panel:
		v.turned(slot, "close")
	case r == '!':
		v.turned(slot, "break")
	case r == '"':
		v.turned(slot, "stack")
	case r == '%':
		v.turned(slot, "split")
	case r >= '1' && r <= '9':
		v.turned(slot, string(r))
	case r == ';':
		v.s.focusOn(v.was)
	case r == '?':
		v.help = true
	}
}

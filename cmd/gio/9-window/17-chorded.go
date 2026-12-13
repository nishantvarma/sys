// chorded does what rune r, typed after the prefix `, asks, as tmux does, the
// frame's tabs standing for tmux's windows
// (`cmd/studio/cheatsheet:/the prefix/`). Any other rune does nothing. The
// arrows and Tab come as keys, not as text, so input does those.
func (v *window) chorded(r rune) {
	slot := v.s.order[v.s.eye].name
	switch {
	case r == 'c':
		v.turned(slot, "new")
	case r == 'k' && slot == v.s.panel:
		p := v.s.panes[slot]
		p.mark = nil
		p.term.Clear()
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

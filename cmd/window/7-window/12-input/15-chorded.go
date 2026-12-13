// chorded does what rune r, typed after the prefix `, asks, as tmux does, the
// frame's tabs standing for tmux's windows (`doc/usage.md:/The prefix/`): a
// digit goes to the terminal of that name, from any pane, and another rune
// does what frameKeys says, if they say one. The arrows and Tab come as keys,
// not as text, so stroke does those.
func (v *window) chorded(r rune) {
	act := bound("` " + string(r))
	if '1' <= r && r <= '9' {
		act = turns("%" + string(r))
	}
	if act != nil {
		act(v)
	}
}

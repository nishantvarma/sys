// letter does a rune typed to program p. ` is the window's prefix: the rune
// after it says what to do (bound), and a second ` types one. A terminal takes
// it live, its mark cleared, unless something is asked over it. A program that
// fills the tab has it from X (release), and where that takes no keys it is
// back here, again, for the terminal.
func (v *window) letter(p *program, r rune) {
	tick, was := r == '`', v.chord
	again := tick && v.heard == v.passed
	v.chord = tick && !was && !again
	switch {
	case v.chord: // the prefix: the next says what, and may come
		v.release(false)
	case was && !tick:
		if act := bound("` " + strings.Replace(string(r), " ",
			"space", 1)); act != nil {
			act(v)
		}
	case tick && !again && v.bottom == nil && v.s.slot(v.s.eye) != 0:
		v.passed = v.heard
		v.release(true)
	case p.term != nil && !p.asking:
		p.mark = nil
		live(p.term)
		p.term.Type(r, 0)
	case unicode.IsPrint(r):
		p.pressed(string(r))
	}
}

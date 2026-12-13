// letter does a rune typed to pane p. ` is the frame's prefix: the rune after
// it says what to do (chorded), and a second ` types one. A terminal takes it
// live, its mark cleared, unless something is asked over it (relabel).
func (v *window) letter(p *pane, r rune) {
	tick, was := r == '`', v.chord
	v.chord = tick && !was && !v.help
	switch {
	case v.chord: // the prefix: the next says what
	case v.help:
		v.help = false
	case was && !tick:
		v.chorded(r)
	case p.term != nil && !p.asking:
		p.mark = nil
		live(p.term)
		p.term.Type(r, 0)
	case unicode.IsPrint(r):
		p.pressed(string(r))
	}
}

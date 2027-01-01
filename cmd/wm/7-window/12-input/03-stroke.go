// stroke does a key pressed in program p, one with a name or with ctrl or alt
// held. The window's own come first (bound), after the prefix by theirs, and
// any other key gives the prefix up. The rest go to a program as tty names
// them (keyName), ctrl-c as its INT, and ctrl-v pastes. To a terminal they go
// as vt names them (typed), clearing its mark, but for those that move its
// view (vt.Paged), and, as in st, ctrl-shift-v pastes and ctrl-shift-c copies
// what is marked (marks). Of a tab that another program fills only those after
// the prefix come here, or all where that program takes none.
func (v *window) stroke(p *program, k win.Key) {
	v.selected = nil
	name, own := keyName(k), strings.ToLower(k.Name) // f1, say
	if v.chord {
		own = "` " + own
	}
	act := bound(own)
	switch {
	case act != nil:
		v.chord = false
		act(v)
	case v.chord:
		v.chord = false
	case p.term != nil && k.Shift && name == "C-v":
		v.w.Paste(tty.Clipboard)
	case p.term != nil && k.Shift && name == "C-c":
		v.w.Copy(tty.Clipboard, marks(p.term, p.mark))
	case p.term != nil && !p.asking:
		if !p.term.Paged(termKeys[k.Name], mods(k.Held)) {
			p.mark = nil
			typed(p.term, k)
		}
	case name == "C-c":
		p.pressed(tty.KInt)
	case name == "C-v":
		v.w.Paste(tty.Clipboard)
	default:
		p.pressed(name)
	}
}

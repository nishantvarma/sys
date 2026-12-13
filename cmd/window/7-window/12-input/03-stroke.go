// stroke does a key pressed in pane p, one with a name or with ctrl or alt
// held. After the prefix an arrow goes to the pane that way (toward) and Tab
// to the terminal shown before (last). The frame's own keys come next (bound),
// and any other key gives the prefix up. The rest go to a program as tty names
// them (keyName), ctrl-c as its INT, and ctrl-v pastes. To a terminal they go
// as vt names them (typed), clearing its mark, but for those that move its
// view (vt.Paged), and, as in st, ctrl-shift-v pastes and ctrl-shift-c copies
// what is marked (marks).
func (v *window) stroke(p *pane, k win.Key) {
	v.selected = nil
	way, arrow := ways[k.Name]
	act := bound(strings.ToLower(k.Name)) // f1, say
	name := keyName(k)
	switch {
	case v.chord && arrow:
		v.chord = false
		v.toward(way)
	case v.chord && k.Name == tty.KTab:
		v.chord = false
		v.s.last()
	case act != nil:
		act(v)
	case v.chord || v.help:
		v.chord, v.help = false, false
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

// onCells takes the mouse at cell at of terminal p, at.Y as vt.Line counts it;
// down is the button it pressed, and up the one it let go. A left press gives
// the eye, and a click selects the word there (selectWord); a right press
// looks at it, and a middle one hands it to the shell, as in tmux
// (`doc/design/mouse.md`), each in the folder that printed it (folder). A
// double click marks the word, a triple one the line (marked), and a drag the
// cells it goes over; none of them says anything, but letting go makes what is
// marked X's primary selection, and copies it too, but for blanks alone. A
// right or a middle press in the marked cells takes them all (termClicked),
// and the next press or key clears them.
func (v *window) onCells(p *program, m win.Mouse, down, up int,
	at image.Point) {
	switch n := len(p.mark); {
	case down > 0:
		word, dir := termClicked(p.term, p.mark, at), v.s.folder(p)
		p.mark = nil
		switch down {
		case 1:
			p.mark = marked(p.term, v.press(at, m.Time), at)
			v.s.front(p)
		case 2:
			v.s.plumb(word, dir, "-a")
		case 3:
			v.s.plumb(word, dir)
		}
	case up == 1 && n == 2:
		text := marks(p.term, p.mark)
		v.w.Copy(tty.Primary, text)
		if strings.TrimSpace(text) != "" {
			v.w.Copy(tty.Clipboard, text)
		}
	case up == 1 && n == 1:
		p.mark = nil
		v.selected = v.s.selectWord(p, at)
	case p == v.held && n > 0 && v.drags(at):
		p.mark = []image.Point{p.mark[0], at}
	}
}

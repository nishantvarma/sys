// sent gives a program text, and a line's end that it closes on is enter. To
// one that talks every text is a line, so it runs, laid out as the program
// takes it (prompt.Typed). A view takes no text, so there it is what the
// program is to do, a key by its verb (`doc/design/view.md:/and a message is
// another/`). It is false for a program that ended.
func (p *program) sent(text string) bool {
	text, enter := strings.CutSuffix(text, NL)
	if p.talks() {
		text, enter = prompt.Typed(p.called(), text), true
	}
	switch {
	case p.gone:
		return false
	case p.term != nil:
		p.term.Paste(text)
		if enter {
			p.term.Key(vt.Enter, 0)
		}
	case !p.paste(text):
		p.key(tree.Key{Verb: text})
	case enter:
		p.pressed(tty.KEnter)
	}
	return true
}

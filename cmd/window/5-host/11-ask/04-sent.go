// sent gives a pane text, and a line's end that it closes on is enter, as fr
// type does in tmux (`cmd/fr/3-verbs/09-type/02-typed.go`). To a program that
// talks every text is a line, so it runs, laid out as the program takes it
// (prompt.Typed). A view takes no text, so there it is what the program is to
// do, a key by its verb (`doc/design/view.md:/and a message is another/`). It
// is false for a pane whose program ended.
func (p *pane) sent(text string) bool {
	text, enter := strings.CutSuffix(text, NL)
	if p.talks {
		text, enter = prompt.Typed(p.running(), text), true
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
		p.key(outline.Key{Verb: text})
	case enter:
		p.pressed(tty.KEnter)
	}
	return true
}

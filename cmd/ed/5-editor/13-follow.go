// follow keeps the selection on its text when line l gains d runes at its
// start, or loses them where d is below 0, as indent and dedent make it. An
// end at column 0 holds the line start, so whole lines stay whole.
func (e *editor) follow(l, d int) {
	for _, p := range []*pos{&e.caret.anchor, &e.caret.head} {
		if p.line == l && p.col > 0 {
			p.col = max(0, p.col+d)
		}
	}
	e.goal = e.caret.head.col
}

// joinLines puts one space in the place of a line's break and the blanks
// around it, and none where either line is blank: at each break between the
// lines selected, or with one line at the break it ends in.
func (e *editor) joinLines() {
	b := e.b
	a, c := e.rng()
	if a.line >= b.last() {
		e.halt("no line below")
		return
	}
	e.snapshot()
	for range max(1, c.line-a.line) {
		end, next := lineEnd(b, a), pos{a.line + 1, 0}
		for end.col > 0 && classAt(b, back(b, end)) == tty.Blank {
			end.col--
		}
		for end.col > 0 && next.col < b.lineLen(next.line) &&
			classAt(b, next) == tty.Blank {
			next.col++
		}
		b.cut(end, back(b, next))
		if end.col > 0 && classAt(b, end) != tty.Blank {
			b.paste(end, []rune{' '})
		}
		e.place(end)
	}
}

// link draws a link from the one box's border to the other's, or to a cell
// from it where a head or a word is.
func (p *page) link(l *link) {
	from, to := l.ends()
	start, end := l.up.at[0]+l.up.size[0]-1, l.low.at[0]
	if l.up.line() {
		start = l.up.at[0]
	}
	if l.up.word() || l.upHead {
		start++
	}
	if l.low.word() || l.lowHead {
		end--
	}
	if from == to {
		p.line(p.cell(start, from), p.cell(end, to))
	} else {
		p.line(p.cell(start, from), p.cell(l.turn, from))
		p.line(p.cell(l.turn, from), p.cell(l.turn, to))
		p.line(p.cell(l.turn, to), p.cell(end, to))
	}
	heads := []rune("▲▼")
	if p.right {
		heads = []rune("◀▶")
	}
	if l.upHead {
		p.runes[p.cell(start, from)] = heads[0]
	}
	if l.lowHead {
		p.runes[p.cell(end, to)] = heads[1]
	}
}

// needs is the least size at which a program shows all that it does at w by h:
// a terminal its rows, a text its lines and its foot, and a view the same
// rows, none of them cut or filled anew. The first two say what they hold,
// which may be more than w by h. It is none where nothing shows yet.
func (p *program) needs(w, h int) (cols, rows int) {
	switch {
	case p == nil, p.term == nil && p.tree == nil:
		return 0, 0
	case p.term != nil:
		return extent(p.term)
	case p.isText():
		for _, n := range p.rows {
			line := []rune(n.Text) // and past its end the cursor
			cols = max(cols, gutter+column(line, len(line))+1)
		}
		return cols, len(p.rows) + 1
	}
	const least = 2 // its head and its foot
	says := func(w, h int) (out string) {
		p.v.In(w, h)
		lines := p.list()
		for _, k := range lines[1 : len(lines)-1] {
			words := strings.FieldsFunc(textOf([]*strip{k}),
				func(r rune) bool {
					return r == ' ' || r == '─'
				})
			if len(words) > 0 {
				out += strings.Join(words, " ") + NL
			}
		}
		return out
	}
	h = max(h, least)
	all := says(w, h)
	cols = sort.Search(w, func(n int) bool { return says(n, h) == all })
	rows = least + sort.Search(h-least, func(n int) bool {
		return says(cols, least+n) == all
	})
	p.v.In(p.cols, p.high)
	return cols, rows
}

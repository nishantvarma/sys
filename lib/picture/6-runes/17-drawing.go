// drawing is the picture's boxes and lines in cells, its words aside,
// which go over them (Runes), and clear of them (say).
func (f *Picture) drawing() cells {
	g := grid(f.w, f.h)
	for _, l := range f.lanes {
		row := l.y + 1
		if len(l.kids) > 0 {
			row++
		}
		g.write(0, row, l.label)
		if len(l.kids) == 0 {
			l.runes(g, 0)
			continue
		}
		for i, t := range l.lines {
			g.write(0, row+1+i, t)
		}
		for _, k := range l.kids {
			k.runes(g, 1)
		}
	}
	for _, m := range f.arrows {
		m.runes(g)
	}
	return g
}

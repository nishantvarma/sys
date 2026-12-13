// runes draws m's line from its tail, in the border it leaves, to its
// head, beside the border it arrives at.
func (m *arrow) runes(g cells) {
	x0, y0 := int(m.tail[0]), int(m.tail[1])
	x1, y1 := int(m.head[0]), int(m.head[1])
	if y0 == y1 {
		d := sign(x1 - x0)
		g.leave(x0, y0, '├', '┤', '─', d > 0)
		for x := x0 + d; (x1-d-x)*d > 0; x += d {
			g.line(x, y0, '─')
		}
		g.put(x1-d, y0, pick(d > 0, '▶', '◀'))
		return
	}
	d := sign(y1 - y0)
	g.leave(x0, y0, '┬', '┴', '│', d > 0)
	bend := y1
	if x0 != x1 {
		bend = y0 + (y1-y0)/2
	}
	for y := y0 + d; (bend-y)*d > 0 && (y1-d-y)*d > 0; y += d {
		g.line(x0, y, '│')
	}
	if x0 != x1 {
		h := sign(x1 - x0)
		g.line(x0, bend, turn(d, h))
		for x := x0 + h; (x1-x)*h > 0; x += h {
			g.line(x, bend, '─')
		}
		g.line(x1, bend, turn(-d, -h))
		for y := bend + d; (y1-d-y)*d > 0; y += d {
			g.line(x1, y, '│')
		}
	}
	g.put(x1, y1-d, pick(d > 0, '▼', '▲'))
}

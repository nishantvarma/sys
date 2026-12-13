func (m *arrow) svg(s *strings.Builder) {
	x0, y0 := m.tail[0]*cellW, m.tail[1]*cellH
	x1, y1 := m.head[0]*cellW, m.head[1]*cellH
	l := math.Hypot(x1-x0, y1-y0)
	ux, uy := (x1-x0)/l, (y1-y0)/l
	const long, half = 7.0, 3.5 // the head's length, and half its width
	bx, by := x1-ux*long, y1-uy*long
	fmt.Fprintf(s, `<path class="msg" d="M%s %sL%s %s"/>`+"\n",
		px(x0), px(y0), px(bx+ux), px(by+uy))
	fmt.Fprintf(s, `<path class="head" d="M%s %sL%s %sL%s %sZ"/>`+"\n",
		px(x1), px(y1), px(bx-uy*half), px(by+ux*half),
		px(bx+uy*half), px(by-ux*half))
}

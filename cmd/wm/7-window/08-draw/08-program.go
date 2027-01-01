// program draws program p on its part of the picture, once it knows the size
// (fit). What is in a terminal, or a console at the front, is drawn as st
// draws it (term), with what is asked over its last row. That covers the
// program's slot, unless another program fills the tab, which shows instead.
func (v *window) program(on *image.RGBA, p *program) {
	in := on.Rect
	p.fit(max(1, in.Dx()/v.text.cell), max(1, in.Dy()/cellH))
	at := v.bodyOf(p).Add(v.off)
	if slot := v.s.slot(p); slot != 0 {
		v.slots[slot] = win.Slot{At: at}
		return
	}
	v.slots[p.slot] = win.Slot{At: at, Over: []image.Rectangle{at}}
	if p.term != nil {
		v.term(on, p)
		if p.asking {
			v.row(on, p, p.asked().pad(p.cols, ""),
				in.Min.Add(image.Pt(0, (p.high-1)*cellH)))
		}
		return
	}
	for y, k := range p.strips() {
		v.row(on, p, k, in.Min.Add(image.Pt(0, y*cellH)))
	}
	v.fresh(on, p)
}

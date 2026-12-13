// pane draws pane p in area, and tells its program and its console the size,
// in cells, when that changes. A terminal, a shell's or a program's console at
// the front, is drawn as st draws one (term); one whose shell ended says so.
func (v *window) pane(gtx layout.Context, p *pane, area image.Rectangle) {
	defer clip.Rect(area).Push(gtx.Ops).Pop()
	if p.term != nil && p.gone && p.cons == nil {
		said := " " + p.name + ": the shell ended"
		if p.name == v.s.panel {
			said += "; + opens another"
		}
		k := (&strip{}).add(said, palette.Faint, "", false)
		v.line(gtx, k, area.Min)
		return
	}
	if p.term != nil {
		v.term(gtx, p, area)
		return
	}
	cols, high, cw, h := v.cells(gtx, area)
	if cols != p.cols || high != p.high {
		p.cols, p.high = cols, high
		p.v.In(cols, high)
		p.send("size", object{"w": cols, "h": high})
		if p.cons != nil { // what it runs starts at the slot's size
			p.cons.Resize(cols, high)
			vt.Setsize(p.pty, cols, high)
		}
	}
	lines := p.strips()
	for y, l := range lines {
		for i, r := range l.runs {
			if r.cur != none {
				l.runs[i].cur = v.shaped(gtx, p, r.cur,
					r.cur == beam)
			}
		}
		v.line(gtx, l, area.Min.Add(image.Pt(0, y*h)))
	}
	v.fresh(gtx, p, area, h)
	v.hits = append(v.hits, hit{area, p, cw, h})
}

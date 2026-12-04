// pane draws pane p in area, telling its program the size when that
// changes, and its console, in a terminal's cells; a terminal as st draws
// one, a shell's or a program's console come to the front (term), or, its
// shell ended, says so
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
		p.v.In(0, 0, cols, high)
		p.send("size", object{"w": cols, "h": high})
		if p.cons != nil { // what it runs starts at the slot's size
			p.cons.Resize(cols, high)
			vt.Setsize(p.pty, cols, high)
		}
	}
	lines := p.strips()
	if p.asking && len(lines) > 0 {
		lines[len(lines)-1] = (&strip{}).add(p.asked(), "", "", false)
	}
	for y, l := range lines {
		v.line(gtx, l, area.Min.Add(image.Pt(0, y*h)))
	}
	v.hits = append(v.hits, hit{area, p, cw, h})
}

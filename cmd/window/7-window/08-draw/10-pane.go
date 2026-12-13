// pane draws pane p in area, once its program knows the size (fit). A
// terminal, a shell's or a program's console at the front, is drawn as st
// draws one (term), what is asked of it over its last row (relabel); one whose
// shell ended says so.
func (v *window) pane(on *image.RGBA, p *pane, area image.Rectangle) {
	on = on.SubImage(area).(*image.RGBA)
	if p.term != nil && p.gone && p.cons == nil {
		said := " " + p.name + ": the shell ended"
		if p.name == v.s.panel {
			said += "; + opens another"
		}
		k := (&strip{}).add(said, palette.Faint, "", false)
		v.line(on, k, area.Min)
		return
	}
	cw := v.text.cell
	p.fit(max(1, area.Dx()/cw), max(1, area.Dy()/cellH))
	v.hits = append(v.hits, hit{area, p})
	if p.term != nil {
		v.term(on, p, area)
		if p.asking {
			v.row(on, p, p.asked().pad(p.cols, ""),
				area.Min.Add(image.Pt(0, (p.high-1)*cellH)))
		}
		return
	}
	for y, k := range p.strips() {
		v.row(on, p, k, area.Min.Add(image.Pt(0, y*cellH)))
	}
	v.fresh(on, p, area)
}

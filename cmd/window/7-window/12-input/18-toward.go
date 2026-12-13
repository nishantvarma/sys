// toward gives the eye to the pane drawn next to the one with it, the way d
// points, as tmux's select-pane -L, -R, -U and -D do. Of the panes drawn past
// that edge and across from it, it takes the one the eye was on before, else
// the first; with none, the eye stays.
func (v *window) toward(d image.Point) {
	eye := v.s.order[v.s.eye]
	var from image.Rectangle
	for _, h := range v.hits {
		if h.p == eye {
			from = h.area
		}
	}
	way := from.Union(from.Add(d.Mul(1 << 20)))
	var near *pane
	for _, h := range v.hits {
		if h.p != eye && h.area.Overlaps(way) &&
			(near == nil || h.p == v.was) {
			near = h.p
		}
	}
	v.s.focusOn(near)
}

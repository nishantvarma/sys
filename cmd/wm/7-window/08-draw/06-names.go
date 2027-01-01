// names draws the names of a group, or in the bottom row of the desk's groups.
// Where you are, a name is white on grey: the tab with the eye, and each group
// that has it. Any other is soft, and one that says something (says) is in
// that colour instead. A name that shows is bold, and on a tag it is on grey
// too.
func (v *window) names(on *image.RGBA, g *desk.Spot) {
	band := look.Back
	if h := v.hand; h != nil && h.into.Is(g.Run) && g.In != nil {
		band = look.Selection // it takes what the hand has
	}
	fill(on, v.band(g), hex(band))
	for _, w := range v.tag(g) {
		bg, ink := band, look.Soft
		here := w.Holds(v.s.eye.run)
		if here {
			ink = look.Fore
		}
		ink = cmp.Or(v.s.says(w.Spot, false), ink)
		if here || g.In != nil && w.Shows() {
			bg = look.Bar
		}
		k := (&strip{}).add(" "+w.Text+" ", ink, bg, w.Shows())
		at := v.body(desk.Place{X: g.At.X + w.X - 1, Y: g.At.Y}).Min
		v.line(on, k, at)
		if dot := v.s.says(w.Spot, true); dot != "" {
			at = at.Add(image.Pt((k.w-1)*v.text.cell+2, cellH/2-3))
			fill(on, image.Rectangle{Min: at,
				Max: at.Add(image.Pt(6, 6))}, hex(dot))
		}
	}
}

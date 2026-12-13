// slot draws the tabs a slot shows in area, each in an equal part, side by
// side, or one above another in whole rows for the panel where ` " asked, with
// a rule between. A frame's slot has its line over them, a row and a half
// high: its tabs' names from the left, each a button, and each tab shown edged
// on top (tabBar).
func (v *window) slot(gtx layout.Context, name string,
	area image.Rectangle, cw int) {
	defer clip.Rect(area).Push(gtx.Ops).Pop()
	shown, h := v.s.shown(name), gtx.Dp(cellH)
	if k, chips := v.s.tabBar(name, area.Dx()/cw); k != nil {
		row := area
		row.Max.Y = row.Min.Y + h*3/2
		v.line(gtx, k, row.Min.Add(image.Pt(0, h/4)))
		for _, p := range shown {
			on := slices.Index(v.s.tabs[name], p)
			if on >= len(chips) {
				continue
			}
			// the edge goes under the rule that a slot below
			// another has on its top
			c, at := chips[on], row.Min.Add(image.Pt(0, 1))
			fill(gtx, image.Rectangle{
				Min: at.Add(image.Pt(c.From*cw, 0)),
				Max: at.Add(image.Pt(c.To*cw, 2)),
			}, hex(palette.Accent))
		}
		v.bars = append(v.bars, barHit{row, name, chips})
		area.Min.Y = row.Max.Y
	}
	down, n := v.s.down && name == v.s.panel, len(shown)
	for i, p := range shown {
		part, rule := area, area
		if down { // whole rows, the rule drawn over a row's blank top
			part.Min.Y += area.Dy() * i / n / h * h
			part.Max.Y = area.Min.Y + area.Dy()*(i+1)/n/h*h
			rule.Min.Y, rule.Max.Y = part.Min.Y, part.Min.Y+1
		} else { // the rule takes a column of its own, before the part
			part.Min.X += area.Dx()*i/n + min(i, 1)
			part.Max.X = area.Min.X + area.Dx()*(i+1)/n
			rule.Min.X, rule.Max.X = part.Min.X-1, part.Min.X
		}
		if i == n-1 {
			part.Max = area.Max
		}
		v.pane(gtx, p, part)
		if i > 0 {
			fill(gtx, rule, hex(palette.Rule))
		}
	}
}

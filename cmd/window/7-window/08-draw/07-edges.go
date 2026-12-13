// edges draws in row, under the names of slot name's tabs, what is said of
// each. A tab in sight stands in a soft box with round corners, which has a
// blue edge at its foot where keys go. The only tab of a slot has no chip, so
// an edge over the whole row says it, blue where keys go and grey elsewhere.
// The tab shown there before, where Tab goes back to, has a grey line under
// it.
func (v *window) edges(on *image.RGBA, name string, row image.Rectangle,
	chips []view.Chip) {
	const round = 5 // a corner's radius
	for _, p := range v.s.tabs[name] {
		r, i := row, slices.IndexFunc(chips, func(c view.Chip) bool {
			return c.Name == p.tab
		})
		if i >= 0 {
			r = v.across(row, chips[i])
		}
		switch shown := slices.Contains(v.s.order, p); {
		case shown && i < 0:
			r.Min.Y++ // under the rule over a slot below another
			r.Max.Y = r.Min.Y + 2
			ink := palette.Quiet
			if v.keys(p) {
				ink = palette.Accent
			}
			fill(on, r, hex(ink))
		case shown:
			in := image.Pt(v.text.cell/2, 3)
			r = image.Rectangle{r.Min.Add(in), r.Max.Sub(in)}
			box(on, r, round, hex(palette.Bar))
			if v.keys(p) {
				r = image.Rect(r.Min.X+round, r.Max.Y-2,
					r.Max.X-round, r.Max.Y)
				fill(on, r, hex(palette.Accent))
			}
		case i >= 0 && p == v.s.panes[name].before:
			r.Min.Y = r.Max.Y - 2
			fill(on, r, hex(palette.Quiet))
		}
	}
}

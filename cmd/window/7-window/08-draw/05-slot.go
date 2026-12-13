// slot draws the tabs a slot shows in area, each in an equal part (share),
// side by side, or one above another for the panel where ` " asked. A frame's
// slot, but not a lone one, has its line over them, a row and a half high: its
// tabs' names from the left, each a button (tabBar, edges).
func (v *window) slot(on *image.RGBA, name string, area image.Rectangle) {
	on = on.SubImage(area).(*image.RGBA)
	if !v.s.lone() {
		row := area
		row.Max.Y = row.Min.Y + cellH*3/2
		names, chips := v.s.tabBar(name, area.Dx()/v.text.cell)
		v.edges(on, name, row, chips)
		for i, c := range chips {
			at := image.Pt((c.From+1)*v.text.cell, cellH/4)
			v.line(on, (&strip{}).put(names[i]), row.Min.Add(at))
		}
		v.bars = append(v.bars, barHit{row, name, chips})
		area.Min.Y = row.Max.Y
	}
	shown := v.s.shown(name)
	equal := make([]int, len(shown))
	for i := range equal {
		equal[i] = 1
	}
	share(on, area, v.s.down && name == v.s.panel, equal,
		func(i int, part image.Rectangle) {
			v.pane(on, shown[i], part)
		})
}

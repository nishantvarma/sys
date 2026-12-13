// share splits r among weights, stacked down or side by side, and has each
// part drawn, with a rule before all but the first. Down, a part is whole rows
// high, so text stands on the grid, and the last has what is left over, the
// half row a tab line takes; the rule covers the part's first row of pixels, a
// row's blank top. Across, the rule takes a column of pixels of its own.
func share(on *image.RGBA, r image.Rectangle, down bool, weights []int,
	draw func(i int, part image.Rectangle)) {
	total, given := 0, 0
	for _, w := range weights {
		total += w
	}
	part := r
	for i, w := range weights {
		given += w
		rule := part
		if down {
			rows := r.Dy() * given / max(1, total) / cellH
			part.Max.Y = r.Min.Y + rows*cellH
			rule.Max.Y = rule.Min.Y + 1
		} else {
			part.Max.X = r.Min.X + r.Dx()*given/max(1, total)
			rule.Max.X = rule.Min.X + 1
			part.Min.X += min(i, 1)
		}
		if i == len(weights)-1 {
			part.Max = r.Max
		}
		draw(i, part)
		if i > 0 {
			fill(on, rule, hex(palette.Rule))
		}
		if down {
			part.Min.Y = part.Max.Y
		} else {
			part.Min.X = part.Max.X
		}
	}
}

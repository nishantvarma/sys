// lay lays slots out in r, stacked down or side by side, each taking its
// weight's share with a rule between, and draws each slot (slot). A slot is
// whole rows high, so text stands on the grid, but for the half row its tab
// line takes, which is left at its foot.
func (v *window) lay(gtx layout.Context, slots []slot, r image.Rectangle,
	down bool, cw int) {
	total, h := 0, gtx.Dp(cellH)
	for _, s := range slots {
		total += s.Weight
	}
	at, given := r.Min, 0
	for i, s := range slots {
		given += s.Weight
		area := r
		if down {
			end := r.Min.Y + (r.Dy()*given/max(1, total))/h*h
			if i == len(slots)-1 {
				end = r.Max.Y
			}
			area.Min.Y, area.Max.Y = at.Y, end
			at.Y = end
		} else {
			end := r.Min.X + r.Dx()*given/max(1, total)
			if i == len(slots)-1 {
				end = r.Max.X
			}
			area.Min.X, area.Max.X = at.X, end
			at.X = end
		}
		edge := area // the rule before the slot
		if down {
			edge.Max.Y = edge.Min.Y + 1
		} else {
			edge.Max.X = edge.Min.X + 1
			area.Min.X++
		}
		if len(s.Kids) > 0 {
			v.lay(gtx, s.Kids, area, !down, cw)
		} else {
			v.slot(gtx, s.Name, area, cw)
		}
		// across, the rule takes a column of pixels; down, it covers
		// the slot's first row of pixels, a row's blank top, so rows
		// keep the grid
		if i > 0 {
			fill(gtx, edge, hex(palette.Rule))
		}
	}
}

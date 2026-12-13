// edges draws the edge on top of each tab that slot name shows: blue where
// keys go, and grey elsewhere. It is over the tab's chip in row, or over the
// whole row for the only tab of a slot, which has no chip. The tab shown there
// before, where Tab goes back to, has a grey line under it.
func (v *window) edges(gtx layout.Context, name string, row image.Rectangle,
	chips []view.Chip) {
	tabs := v.s.tabs[name]
	was := slices.Index(tabs, v.s.panes[name].before)
	if was >= 0 && was < len(chips) &&
		!slices.Contains(v.s.order, tabs[was]) {
		r := across(row, chips[was], v.text.cell)
		r.Min.Y = r.Max.Y - 2
		fill(gtx, r, hex(palette.Quiet))
	}
	row.Min.Y++ // under the rule on top of a slot below another
	row.Max.Y = row.Min.Y + 2
	for _, p := range v.s.shown(name) {
		p.told, p.idle = false, false // seen
		r, ink := row, palette.Quiet
		if v.keys(p) {
			ink = palette.Accent
		}
		if on := slices.Index(tabs, p); on < len(chips) {
			r = across(row, chips[on], v.text.cell)
		}
		fill(gtx, r, hex(ink))
	}
}

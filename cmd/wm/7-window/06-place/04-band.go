// band is where the names of a group are drawn, as wide as the line around it
// and from its first pixel, or of the desk the window's last row.
func (v *window) band(g *desk.Spot) image.Rectangle {
	r := v.pic.Rect
	if r.Min.Y = g.At.Y * cellH; g.In != nil {
		r = v.frame(g)
		r.Max.Y = (g.At.Y + 1) * cellH
	}
	return r
}

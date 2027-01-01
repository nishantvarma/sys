// frame is a group as it is drawn, with the line around it. One in a group
// begins with its own tag, for over that is a tag too.
func (v *window) frame(g *desk.Spot) image.Rectangle {
	r := v.around(g.At)
	if g.In.In != nil {
		r.Min.Y = g.At.Y * cellH
	}
	return r
}

// tag is the row of names of a group, or of the desk (desk.Tag). A group is
// called by its size while an edge is dragged that gives it another.
func (v *window) tag(g *desk.Spot) []desk.Word {
	name, size := g.Line.Name, g.At.Size()
	if h := v.hand; h != nil && h.was != nil &&
		size != h.was.For(g.Run).At.Size() {
		name = size
	}
	return v.s.desk.Tag(g, name)
}

// isShape is whether a line names a shape, and is no group: it has one, and
// nothing that the shape is of.
func (l *Line) isShape() bool {
	return l.Name != "" && l.Shape != "" && l.Text == "" && l.Kids == nil
}

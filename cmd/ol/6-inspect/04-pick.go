// pick is enter on the inspect lens (`inspectKeys`): a verb's row is picked,
// the object's own is looked at, as a right click looks (open).
func pick(l *lensing, ev outline.Key) string {
	if said, ok := picked(l); ok {
		return said
	}
	return l.open(ev)
}

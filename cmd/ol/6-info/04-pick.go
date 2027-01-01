// pick is enter on the info lens (`infoKeys`): a verb's row is picked,
// the object's own is looked at, as a right click looks (open).
func pick(l *lensing, ev tree.Key) string {
	if said, ok := picked(l); ok {
		return said
	}
	return l.open(ev)
}

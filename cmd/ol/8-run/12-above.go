// above does c or enter on a part of the head's path that is no row here, a
// folder above or the file whose line the row is: c makes it this, for the
// lens too (mean), and enter opens it (plumb), whatever the cursor's row is.
// It is false for any other key.
func (l *lensing) above(ev outline.Key) bool {
	_, err := os.Stat(ev.Node)
	if err != nil || trail(l.made.tree.Kids, ev.Node) != nil {
		return false
	}
	switch ev.Name {
	case "c":
		l.mean(ev.Node)
		l.msg = "this: " + nameOf(ev.Node)
	case tty.KEnter:
		l.msg = ""
		plumb(ev.Node)
	default:
		return false
	}
	return true
}

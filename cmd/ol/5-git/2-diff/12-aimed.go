// aimed is what an act takes on the cursor's row, as part reads it, from what
// is staged, or from what is not yet; the error is why it takes nothing there.
func aimed(l *lensing, staged bool) (way []*outline.Node, paths []string,
	at int, err error) {
	way, paths, at = part(l.made.tree, l.cursor())
	switch err = refused(way); {
	case err != nil:
	case staged && way[0].ID != "staged":
		err = errors.New("not staged: s stages it")
	case !staged && way[0].ID == "staged":
		err = errors.New("staged already: u unstages it")
	}
	return way, paths, at, err
}

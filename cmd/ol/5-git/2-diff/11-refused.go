// refused is why the diff's acts take nothing on a row, given the way part
// read: the row is in no change, as in a lens that is no diff, or in a commit
// (committed); nil where they take what the way ends in.
func refused(way []*outline.Node) error {
	switch {
	case len(way) > 0 && way[0].Kind == "commit":
		return committed
	case len(way) == 0 || way[0].Kind != "section" ||
		outline.Placed(way[0].ID):
		return errors.New("no change here")
	case way[0].ID == "unpushed", way[0].ID == "last":
		return committed
	}
	return nil
}

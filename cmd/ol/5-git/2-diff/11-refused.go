// refused is why the diff's acts take nothing on a row, given the way part
// read: the row is in no change, as in a lens that is no diff, or in a commit,
// which is made already, where they change git's index, what the next one
// holds, and only u undoes one (newest); nil where they take what the way ends
// in.
func refused(way []*outline.Node) error {
	switch {
	case len(way) == 0:
	case way[0].Kind == "commit", way[0].ID == "unpushed",
		way[0].ID == "last":
		return errors.New("a commit is made already: u undoes only" +
			" the newest, if not pushed")
	case way[0].Kind == "section" && !outline.Placed(way[0].ID):
		return nil
	}
	return errors.New("no change here")
}

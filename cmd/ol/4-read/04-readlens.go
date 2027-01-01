// readLens is the read lens: the thing's parts as a tree, each named by its
// line, so that a key on a row is a key on that line: a folder's read whole
// (listed), a file's by the reader for its kind (parsed). It follows the
// folders where a change to them shows (folders).
func readLens(th thing) (t *tree.Node, word string, follows []string,
	err error) {
	if th.commit != "" {
		return nil, "a commit", nil, errors.New("a commit has no" +
			" text to read: the diff is what it changed")
	}
	if th.dir {
		t, word, err = listed(th)
	} else {
		t, word, err = parsed(th)
	}
	if err != nil {
		return nil, word, nil, err
	}
	return t, word, folders(th, t), nil
}

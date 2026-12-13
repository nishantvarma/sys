// listed is a folder's tree, read whole, for a folder is an outline as a note
// is (`README.md:/one tree of everything/`). Its README's parts come first;
// then its entries in name order, read level by level (read), but what git
// ignores. Each entry's path and each file's text are paid from a megabyte
// in all (outline.Big), so even a tree of many unread entries stops, the
// word saying where.
func listed(th thing, kind, word string) (*outline.Node, string, error) {
	fi, err := os.Stat(th.path)
	if err != nil {
		return nil, word, err
	}
	s := &listing{th: th, left: outline.Big,
		ignored: ignored(th.path)}
	root := &outline.Node{Kind: kind}
	if err := s.folder(root, th.path, []os.FileInfo{fi}); err != nil {
		return nil, word, err
	}
	s.read()
	switch {
	case len(root.Kids) == 0:
		return nil, word, errors.New("an empty folder")
	case s.why != nil:
		word += ": " + s.why.Error()
	}
	return root, word, nil
}

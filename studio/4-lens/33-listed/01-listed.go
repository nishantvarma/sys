// listed is a folder's tree, of kind, read whole, for a folder is an
// outline as a note is (`README.md:/the filesystem is the outline/`):
// first its own note, its README (outline.Note), whose parts are the
// folder's own, as page/list leads with it
// (`medium/page/list:/the folder's own text/`); then each of its entries,
// in the order of their names, a folder's entries under it in turn
// (folder), read level by level (read). What it holds, each entry's path
// and each file's text, is read to a megabyte in all, as big as one note
// may be (outline.Big), and past it the read stops, the word saying where:
// so a tree of many entries, each read for nothing, stops all the same.
// A folder that cannot be read, or an empty one, is an error, for the lens
// says why it shows nothing.
func listed(th thing, kind, word string) (*outline.Node, string, error) {
	fi, err := os.Stat(th.path)
	if err != nil {
		return nil, word, err
	}
	s := &listing{th: th, left: outline.Big}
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

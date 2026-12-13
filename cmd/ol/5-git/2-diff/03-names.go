// names are the files git names in list (-z), a row each by letter and its
// path from the top, with no patch under it: the untracked, ?, a folder
// holding only such files folded into one, its path ending in /; or the
// unmerged, U, whose conflict ed resolves.
func names(top, letter string, list []byte) []*outline.Node {
	var files []*outline.Node
	for _, name := range strings.Split(string(list), "\x00") {
		if name != "" {
			files = append(files, &outline.Node{
				ID: filepath.Join(top, name), Kind: "file",
				Text: letter + " " + name})
		}
	}
	return files
}

// edits is the place e edits: the row's, or, on a row of the diff that names
// none, a removed line or a hunk's head, its hunk's first line in its file
// (part); "" for a row in no one file, a section or a commit.
func (l *lensing) edits() string {
	if l.row == "" || outline.Placed(l.row) {
		return l.here()
	}
	way, paths, at := part(l.made.tree, l.row)
	switch {
	case len(way) < 2:
		return ""
	case at > 0:
		return outline.At(paths[0], at)
	}
	return paths[0]
}

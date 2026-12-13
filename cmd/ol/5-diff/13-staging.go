// staging is s, on, or u: what the cursor's row is in (cursor), as part reads
// it, staged or unstaged (apply), the tree made again keeping the cursor where
// it was (took): a hunk, or a line, by git apply --cached, reversed to
// unstage; a file by git add, or git reset, which needs no commit to put it
// back from, as git restore --staged does, and takes a binary or a mode too;
// a section, each file in it so.
func staging(on bool) func(l *lensing, ev outline.Key) string {
	return func(l *lensing, _ outline.Key) string {
		t, row := l.made.tree, l.cursor()
		way, paths, at := part(t, row)
		switch err := refused(way); {
		case err != nil:
			return err.Error()
		case on && way[0].ID == "staged":
			return "staged already: u unstages it"
		case !on && way[0].ID != "staged":
			return "not staged: s stages it"
		}
		hunk, files := []string{"apply", "--cached"}, []string{"add"}
		if !on {
			hunk = append(hunk, "--reverse")
			files = []string{"reset", "-q"}
		}
		err := apply(t.ID, way, paths, at, hunk, files...)
		if err != nil {
			return err.Error()
		}
		l.acted = row
		return ""
	}
}

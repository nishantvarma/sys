// staging is s, on, or u: what the cursor's row is in (cursor), as part reads
// it, staged or unstaged (apply), the tree made again keeping the cursor where
// it was (took): a hunk, or a line, by git apply --cached, reversed to
// unstage; a file by git add, or git reset, which needs no commit to put it
// back from, as git restore --staged does, and takes a binary or a mode too;
// a section, each file in it so. A change goes from unstaged to staged to
// unpushed, and u is a step back from either: it undoes the newest commit too
// (uncommitted).
func staging(on bool) func(l *lensing, ev outline.Key) string {
	return func(l *lensing, _ outline.Key) string {
		top := l.made.tree.ID
		way, paths, at, err := aimed(l, !on)
		switch {
		case !on && newest(way):
			err = uncommitted(top, way[1].ID)
		case err == nil:
			hunk, files := []string{"apply", "--cached"},
				[]string{"add"}
			if !on {
				hunk = append(hunk, "--reverse")
				files = []string{"reset", "-q"}
			}
			err = apply(top, way, paths, at, hunk, files...)
		}
		if err == nil {
			l.acted = l.cursor()
		}
		return why(err)
	}
}

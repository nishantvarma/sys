// discarded is X, as magit's k: what the row is in, as part reads it, put back
// as git holds it staged (apply). X asks first, naming it, the light showing
// it, and y takes it while git still holds it as it was read (still): a hunk,
// or a line, by its patch reversed in the work tree; a file by git restore, an
// untracked one, or a folder of them, by going itself; a section, each file in
// it so. What the files held is in gone first (`sh/take`), so none is lost.
func discarded(l *lensing, _ outline.Key) string {
	way, paths, at, err := aimed(l, false)
	switch {
	case err != nil:
		return err.Error()
	case way[0].ID == "unmerged":
		return "unmerged: ed resolves it, s marks it so"
	}
	top, what := l.made.tree.ID, "all "+way[0].ID
	if len(way) > 1 {
		what, _ = filepath.Rel(top, paths[0])
	}
	if len(way) > 2 {
		what = fmt.Sprintf("the hunk at %s:%d", what, at)
	}
	if !outline.Sure(l.ui, "discard "+what) {
		return ""
	}
	if !still(top, way[len(way)-1]) {
		return "changed since it was read"
	}
	untracked := way[0].ID == "untracked"
	err = toGone(!untracked, paths)
	if err == nil && !untracked {
		err = apply(top, way, paths, at, []string{"apply",
			"--reverse"}, "restore")
	}
	if err == nil {
		l.acted = l.cursor()
	}
	return why(err)
}

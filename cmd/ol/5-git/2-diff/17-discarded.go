// discarded is X, as magit's k: what the row is in, as part reads it, put back
// as git holds it staged (apply). X asks first, naming it, the light showing
// it, and y takes it while git still holds it as it was read (still): a hunk,
// or a line, by its patch reversed in the work tree; a file by git restore, an
// untracked one, or a folder of them, by going itself; a section, each file in
// it so. What the files held is in gone first (`sh/take`), so none is lost.
func discarded(l *lensing, _ outline.Key) string {
	t, row := l.made.tree, l.cursor()
	way, paths, at := part(t, row)
	switch err := refused(way); {
	case err != nil:
		return err.Error()
	case way[0].ID == "staged":
		return "staged already: u unstages it"
	case way[0].ID == "unmerged":
		return "unmerged: ed resolves it, s marks it so"
	}
	what := "all " + way[0].ID
	if len(way) > 1 {
		what, _ = filepath.Rel(t.ID, paths[0])
	}
	if len(way) > 2 {
		what = fmt.Sprintf("the hunk at %s:%d", what, at)
	}
	if !outline.Sure(l.ui, "discard "+what) {
		return ""
	}
	if !still(t.ID, way[len(way)-1]) {
		return "changed since it was read"
	}
	untracked := way[0].ID == "untracked"
	if err := toGone(!untracked, paths); err != nil {
		return err.Error()
	}
	if !untracked {
		if err := apply(t.ID, way, paths, at, []string{"apply",
			"--reverse"}, "restore"); err != nil {
			return err.Error()
		}
	}
	l.acted = row
	return ""
}

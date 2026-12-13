// discarded is d, as magit's k: what the row is in, as part reads it, put back
// as git holds it staged (apply). d says what it would take, the light showing
// it, and d again takes it, as acme's Del does, while git still holds it as it
// was when d said it (still); another key takes it back (run): a hunk, or a
// line, by its patch reversed in the work tree; a file by git restore, an
// untracked one, or a folder of them, by git clean; a section, each file in it
// so.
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
	if lit := way[len(way)-1]; l.armed == nil || l.armed.ID != lit.ID {
		l.armed = lit
		what := way[0].ID
		if len(way) > 1 {
			what, _ = filepath.Rel(t.ID, paths[0])
		}
		if len(way) > 2 {
			what = fmt.Sprintf("the hunk at %s:%d", what, at)
		}
		return what + " — d again to discard"
	}
	if !still(t.ID, l.armed) {
		return "changed since it was read: R reads it again"
	}
	files := []string{"restore"}
	if way[0].ID == "untracked" {
		files = []string{"clean", "-f", "-d"}
	}
	if err := apply(t.ID, way, paths, at, []string{"apply", "--reverse"},
		files...); err != nil {
		return err.Error()
	}
	l.acted = row
	return ""
}

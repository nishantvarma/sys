// shown runs git show in a terminal on the commit the cursor's row is in, as
// part reads it, hist's or one the diff holds unpushed (`cmd/ol/README.md`):
// whole, but in hist on a file or a folder, whose rows are the commits that
// touched it, its change there alone. It is false on a row that is no commit,
// which enter opens as any other.
func shown(l *lensing) (string, bool) {
	t := l.made.tree
	way, _, _ := part(t, l.cursor())
	if len(way) == 0 || way[len(way)-1].Kind != "commit" {
		return "", false
	}
	args := []string{way[len(way)-1].ID}
	in := under(t.ID, l.see(l.at).path)
	if len(way) == 1 && in != "." { // hist's
		args = append(args, "--", in)
	}
	return why(opened(t.ID, `GIT_LITERAL_PATHSPECS=1 git show "$@"`,
		args...)), true
}

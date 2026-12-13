// shown runs git show in the panel on the commit the cursor's row is in, as
// part reads it, the log's or one the diff holds unpushed
// (`doc/todo/04-studio/16-log`): whole, but in the log of a file or a folder,
// whose rows are the commits that touched it, its change there alone. It is
// false on a row that is no commit, which enter opens as any other.
func shown(l *lensing) (string, bool) {
	t := l.made.tree
	way, _, _ := part(t, l.cursor())
	if len(way) == 0 || way[len(way)-1].Kind != "commit" {
		return "", false
	}
	args := []string{way[len(way)-1].ID}
	path, _ := outline.Address(l.at)
	if in := under(t.ID, path); len(way) == 1 && in != "." { // the log's
		args = append(args, "--", in)
	}
	err := panel(t.ID, `GIT_LITERAL_PATHSPECS=1 git show "$@"`, args...)
	if err != nil {
		return err.Error(), true
	}
	return "", true
}

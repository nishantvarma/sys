// topOf is the top folder of the repository a path is in, and the folders
// where a change to its history shows (refs), as git says them in one run: its
// own folder, a worktree's own, and the one its worktrees share.
func topOf(path string) (string, []string, error) {
	out, err := git(folder(path), "", "rev-parse",
		"--path-format=absolute", "--show-toplevel", "--git-dir",
		"--git-common-dir")
	f := strings.Split(strings.TrimSpace(string(out)), "\n")
	if err != nil || len(f) < 3 {
		return "", nil, err
	}
	return f[0], refs(f[1], f[2]), nil
}

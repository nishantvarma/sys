// branches are what the repository's history is of: HEAD, the branch it pushes
// to, and main, or master, where each is, so that one gone apart from HEAD is
// a lane of its own; and up, the branch it pushes to, "" for none.
func branches(top string) (revs []string, up string, err error) {
	out, err := git(top, "", "for-each-ref",
		"--format=%(HEAD)%00%(refname)%00%(upstream)",
		"refs/heads", "refs/remotes")
	if err != nil {
		return nil, "", err
	}
	is := map[string]bool{}
	for _, l := range strings.Split(strings.TrimSpace(string(out)), "\n") {
		f := strings.Split(l, "\x00")
		if len(f) < 3 {
			continue
		}
		is[f[1]] = true
		if f[0] == "*" {
			up = f[2]
		}
	}
	if !is[up] {
		up = ""
	}
	revs = []string{"HEAD"}
	for _, r := range []string{up, "refs/heads/main",
		"refs/heads/master"} {
		if is[r] {
			revs = append(revs, r)
		}
	}
	return revs, up, nil
}

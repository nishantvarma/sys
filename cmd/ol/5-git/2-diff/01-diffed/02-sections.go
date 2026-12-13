// sections are what git holds changed in the repository at top, by how far
// each change has come: untracked, unstaged, unmerged, staged and unpushed,
// each left out while it holds nothing.
func sections(top string) ([]*outline.Node, error) {
	list, err := git(top, "", "ls-files", "--others", "--exclude-standard",
		"--directory", "--no-empty-directory", "-z")
	if err != nil {
		return nil, err
	}
	diff, err := git(top, "", diffArgs...)
	if err != nil {
		return nil, err
	}
	cached, err := git(top, "", append(diffArgs, "--cached")...)
	if err != nil {
		return nil, err
	}
	merging, err := git(top, "", append(diffArgs, "--name-only",
		"--diff-filter=U", "-z")...)
	if err != nil {
		return nil, err
	}
	ahead, err := unpushed(top)
	if err != nil {
		return nil, err
	}
	unstaged := changed(top, "unstaged", diff, nil)
	held := map[string]bool{}
	for _, f := range unstaged {
		held[f.ID] = true
	}
	var out []*outline.Node
	for _, s := range []*outline.Node{
		{ID: "untracked", Kids: names(top, "?", list)},
		{ID: "unstaged", Kids: unstaged},
		{ID: "unmerged", Kids: names(top, "U", merging)},
		{ID: "staged", Kids: changed(top, "staged", cached,
			func(path string) bool { return held[path] })},
		{ID: "unpushed", Kids: rows(ahead)},
	} {
		if len(s.Kids) > 0 {
			s.Kind, s.Text = "section", s.ID
			tallied(s)
			out = append(out, s)
		}
	}
	return out, nil
}

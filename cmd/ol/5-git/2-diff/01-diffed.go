// diffed is what git holds changed in the repository the thing is in, as
// magit's status has it (`doc/design/lens.md`): the sections untracked,
// unstaged, unmerged and staged, each left out while it holds nothing, then
// unpushed, the commits HEAD has that the branch it pushes to has not, what P
// pushes. With none of these it holds the last three commits, for A to amend
// the one and enter to show each. A commit is a row whose patch git show reads
// (shown), for a branch long unpushed would make the diff the history. Its
// root is the repository's top, the same wherever cur is in it, so that a view
// keeps its folds as cur moves. It follows cur's folders, as the render does,
// and git's (refs), where the index is, which a stage writes.
func diffed(th thing) (*outline.Node, string, []string, error) {
	const word = "the repository's changes, as git says them"
	top, dirs, err := topOf(th.path)
	if err != nil {
		return nil, word, nil, err
	}
	if th.commit != "" {
		return patched(top, th.commit)
	}
	list, err := git(top, "", "ls-files", "--others", "--exclude-standard",
		"--directory", "--no-empty-directory", "-z")
	if err != nil {
		return nil, word, dirs, err
	}
	diff, err := git(top, "", diffArgs...)
	if err != nil {
		return nil, word, dirs, err
	}
	cached, err := git(top, "", append(diffArgs, "--cached")...)
	if err != nil {
		return nil, word, dirs, err
	}
	merging, err := git(top, "", append(diffArgs, "--name-only",
		"--diff-filter=U", "-z")...)
	if err != nil {
		return nil, word, dirs, err
	}
	unstaged := changed(top, "unstaged", string(diff), nil)
	held := map[string]bool{}
	for _, f := range unstaged {
		held[f.ID] = true
	}
	staged := changed(top, "staged", string(cached),
		func(path string) bool { return held[path] })
	_, up, err := branches(top)
	if err != nil {
		return nil, word, dirs, err
	}
	var cs []commit
	if up != "" {
		if cs, err = commits(top, up+"..HEAD"); err != nil {
			return nil, word, dirs, err
		}
	}
	root := &outline.Node{ID: top, Kind: "outline", Text: top}
	for _, s := range []*outline.Node{
		{ID: "untracked", Kids: names(top, "?", list)},
		{ID: "unstaged", Kids: unstaged},
		{ID: "unmerged", Kids: names(top, "U", merging)},
		{ID: "staged", Kids: staged},
	} {
		if len(s.Kids) > 0 {
			s.Kind, s.Text = "section", s.ID
			tallied(s)
			root.Kids = append(root.Kids, s)
		}
	}
	if len(cs) > 0 {
		root.Kids = append(root.Kids, &outline.Node{ID: "unpushed",
			Kind: "section", Text: "unpushed", Kids: rows(cs)})
	}
	if len(root.Kids) == 0 {
		last, err := commits(top, "-n", "3")
		if err != nil {
			return root, word, dirs, err
		}
		root.Kids = []*outline.Node{{ID: "last", Kind: "section",
			Text: "no change since the last commit",
			Kids: rows(last)}}
	}
	return root, word, append(folders(th, root), dirs...), nil
}

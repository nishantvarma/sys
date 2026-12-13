// diffed is what git holds changed in the repository the thing is in, as
// magit's status has it (`doc/design/lens.md`), in sections; on a commit, what
// it changed (patched). With nothing changed it holds the last three commits,
// for A to amend the one and enter to show each. A commit is a row whose patch
// git show reads (shown), for a branch long unpushed would make the diff the
// history. Its root is the repository's top, the same wherever cur is in it,
// so that a view keeps its folds as cur moves. It follows cur's folders, as
// the render does, and git's (refs), where the index is, which a stage writes.
func diffed(th thing) (*outline.Node, string, []string, error) {
	const word = "the repository's changes, as git says them"
	top, dirs, err := topOf(th.path)
	if err != nil {
		return nil, word, nil, err
	}
	if th.commit != "" {
		return patched(top, th.commit)
	}
	kids, err := sections(top)
	if err != nil {
		return nil, word, dirs, err
	}
	root := &outline.Node{ID: top, Kind: "outline", Text: top, Kids: kids}
	if len(kids) == 0 {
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

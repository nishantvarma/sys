// historied is the commits of the repository the thing is in, newest first, as
// git log has them (`doc/design/lens.md`): on its top, those of HEAD, the
// branch it pushes to and main, as a graph, a lane a branch (lanes); on a
// folder or a file in it, only those that touched it, one lane (commits).
// A commit is a row, as the diff's unpushed are, whose patch git show reads
// (shown). Its root is the repository's top, as the diff's is. It reads the
// newest alone, as many as most, and its word says so when there were as many.
func historied(th thing) (*outline.Node, string, []string, error) {
	word := "the repository's commits, as git says them"
	top, dirs, err := topOf(th.path)
	if err != nil {
		return nil, word, nil, err
	}
	in := under(top, th.path)
	args := []string{"HEAD", "--", in}
	if in != "." {
		word = "the commits that touched it, as git says them"
	} else if args, _, err = branches(top); err != nil {
		return nil, word, dirs, err
	}
	cs, err := commits(top, args...)
	if err != nil {
		return nil, word, dirs, err
	}
	root := &outline.Node{ID: top, Kind: "outline", Text: top}
	if len(cs) == 0 {
		return root, word, dirs, errors.New("no commit touched it")
	}
	if in != "." { // one lane, each commit a parent of none
		for i := range cs {
			cs[i].parents = nil
		}
	}
	lanes(cs)
	root.Kids = rows(cs)
	if len(cs) == most {
		word = strings.Replace(word, "commits",
			fmt.Sprintf("newest %d commits", most), 1)
	}
	return root, word, dirs, nil
}

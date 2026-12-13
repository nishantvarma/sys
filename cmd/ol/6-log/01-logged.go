// logged is the commits of the repository the thing is in, newest first, as
// git log has them (`doc/todo/04-studio/16-log`): on its top, those of HEAD,
// the branch it pushes to and main, as a graph, a lane a branch (lanes); on a
// folder or a file in it, only those that touched it, one lane (commits). A
// commit is a row, as the diff's unpushed are, whose patch git show reads
// (shown). Its root is the repository's top, as the diff's is. It reads the
// newest alone, as many as most, and its word says so when there were as many.
func logged(th thing) (*outline.Node, string, []string, error) {
	whose, that := "the repository's ", ""
	word := func(commits string) string {
		return whose + commits + that + ", as git says them"
	}
	top, dirs, err := topOf(th.path)
	if err != nil {
		return nil, word("commits"), nil, err
	}
	in := under(top, th.path)
	args := []string{"HEAD", "--", in}
	if in != "." {
		whose, that = "the ", " that touched it"
	} else if args, _, err = branches(top); err != nil {
		return nil, word("commits"), dirs, err
	}
	cs, err := commits(top, args...)
	if err != nil {
		return nil, word("commits"), dirs, err
	}
	root := &outline.Node{ID: top, Kind: "outline", Text: top}
	if len(cs) == 0 {
		return root, word("commits"), dirs,
			errors.New("no commit touched it")
	}
	if in != "." { // one lane, each commit a parent of none
		for i := range cs {
			cs[i].parents = nil
		}
	}
	lanes(cs)
	for _, c := range cs {
		root.Kids = append(root.Kids, c.n)
	}
	n := "commits"
	if len(cs) == most {
		n = fmt.Sprintf("newest %d commits", most)
	}
	return root, word(n), dirs, nil
}

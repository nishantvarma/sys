// commits are the newest most commits git log names by args, newest first and
// no parent before its children, as lanes needs them, or as many as args says
// with -n of its own; none on a branch that has no commit yet. Each is a node
// of kind commit, named by its hash, its text the hash, the branches at it,
// and its subject.
func commits(top string, args ...string) ([]commit, error) {
	out, err := git(top, "", append([]string{"log", "--no-color",
		"--topo-order", "--ignore-missing", "-n", strconv.Itoa(most),
		"--format=%H %P%x00%h%d %s"}, args...)...)
	if err != nil {
		return nil, err
	}
	var cs []commit
	for _, l := range strings.Split(strings.TrimSpace(string(out)), NL) {
		head, text, ok := strings.Cut(l, "\x00")
		if !ok || head == "" {
			continue
		}
		id, _, _ := strings.Cut(text, " ")
		n := &outline.Node{ID: id, Kind: "commit", Text: text}
		f := strings.Fields(head)
		cs = append(cs, commit{n, f[0], f[1:]})
	}
	return cs, nil
}

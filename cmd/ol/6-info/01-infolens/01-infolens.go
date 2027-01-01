// infoLens is the info lens (`doc/usage.md:/### Info/`): the thing as an
// object, its address and kind, then the verbs of that kind as c says them
// (verbsOf), but for two called what they are here (given), the first what a
// right click does, and last a row to type a verb.
// A verb's row is named by its key, info#e, with the key and a * where it asks
// first beside it (picked). Its tree is made of the address whole, line too,
// so it follows cur's folder as well as the thing's.
func infoLens(th thing) (*tree.Node, string, []string, error) {
	const word = "its verbs, as c says them"
	win, _ := state.Pane()
	follows := append(folders(th, &tree.Node{}),
		filepath.Dir(state.Path("cur", win)))
	vs, err := verbsOf(th.at)
	if err != nil {
		return nil, word, follows, err
	}
	if len(vs) == 0 {
		return nil, word, follows, errors.New("c knows no kind of it")
	}
	self := &tree.Node{ID: th.at, Kind: vs[0].kind,
		Text: nameOf(th.at), Tags: []string{vs[0].kind}}
	if th.commit != "" {
		self.Text = th.commit[:7]
	}
	root := &tree.Node{ID: th.at, Text: th.at,
		Kids: []*tree.Node{self}}
	for _, v := range vs {
		n := &tree.Node{ID: "info#" + v.key, Kind: "item",
			Text: cmp.Or(given[v.key], v.name),
			Tags: []string{v.key}}
		if v.asks {
			n.Tags = append(n.Tags, "*")
		}
		root.Kids = append(root.Kids, n)
	}
	root.Kids = append(root.Kids, &tree.Node{ID: "info#verb",
		Kind: "item", Text: "type a verb"})
	return root, word, follows, nil
}

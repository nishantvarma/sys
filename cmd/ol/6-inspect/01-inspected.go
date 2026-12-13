// inspected is the inspect lens (`doc/usage.md:/### Inspect/`): the thing as
// an object, its address and kind, then the verbs of that kind as c says them
// (`sh/c:/-v prints/`), the first what a right click does, and last a row to
// type a verb. A verb's row is named by its key, inspect#e, with the key and a
// * where it asks first beside it (picked). Its tree is made of the address
// whole, line too, so it follows cur's folder as well as the thing's.
func inspected(th thing) (*outline.Node, string, []string, error) {
	const word = "its verbs, as c says them"
	win, _ := state.Pane()
	follows := append(folders(th, &outline.Node{}),
		filepath.Dir(state.Path("cur", win)))
	out, err := exec.Command("c", "-v", th.at).Output()
	if err != nil {
		return nil, word, follows, err
	}
	rows := strings.Split(strings.TrimSpace(string(out)), "\n")
	kind, verbs := "", []*outline.Node{}
	for _, row := range rows {
		f := strings.Fields(row) // kind, key, *, name
		if len(f) < 4 {
			continue
		}
		verb := &outline.Node{ID: "inspect#" + f[1], Kind: "item",
			Text: f[3], Tags: []string{f[1]}}
		if f[2] == "*" {
			verb.Tags = append(verb.Tags, "*")
		}
		kind = f[0]
		verbs = append(verbs, verb)
	}
	if kind == "" {
		return nil, word, follows, errors.New("c knows no kind of it")
	}
	self := &outline.Node{ID: th.at, Kind: kind,
		Text: nameOf(th.at), Tags: []string{kind}}
	if th.commit != "" {
		self.Text = th.commit[:7]
	}
	typed := &outline.Node{ID: "inspect#verb", Kind: "item",
		Text: "type a verb"}
	kids := append([]*outline.Node{self}, verbs...)
	root := &outline.Node{ID: th.at, Text: th.at,
		Kids: append(kids, typed)}
	return root, word, follows, nil
}

// print writes the lens's tree once as text, for -p, as the tests read a tree
// (`cmd/ol/test/ol_test.go:/tree is the lens/`), each row its id, a path from
// the folder ol runs in, and its text, as grep prints a hit; a part of a text
// is named whole (spanned), so that a verb takes all of it, and a row of a
// list as the list has it.
func (l *lensing) print() error {
	l.follow()
	th := l.see(l.at)
	tr, _ := l.tree(th)
	if k := tr.Kids; len(k) == 1 && k[0].Kind == "waits" {
		return errors.New(k[0].Text)
	}
	wd, _ := os.Getwd()
	texts := map[string][]string{}
	for p, b := range th.held {
		texts[p] = linesOf(b)
	}
	var walk func(ns []*tree.Node, depth int, after string)
	walk = func(ns []*tree.Node, depth int, after string) {
		for i, n := range ns {
			next := after
			if i+1 < len(ns) {
				next = ns[i+1].ID
			}
			id := n.ID
			if lenses[l.lens].typed && !isList(th.note) {
				id = spanned(texts, id, next)
			}
			text, _, _ := strings.Cut(n.Text, NL)
			fmt.Printf("%s: %s%s\n", rel(wd, id),
				strings.Repeat("  ", depth), text)
			walk(n.Kids, depth+1, next)
		}
	}
	walk(tr.Kids, 0, "")
	return nil
}

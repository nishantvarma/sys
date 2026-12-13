// print writes the lens's tree once as text, for -p, as the tests read a tree
// (`cmd/ol/test/ol_test.go:/tree is the lens/`), each row its id, a path from
// the folder ol runs in, and its text, as grep prints a hit; a part of a text
// is named whole (spanned), so that a verb takes all of it.
func (l *lensing) print(w io.Writer) error {
	if l.at == "" {
		l.at, _ = os.Getwd()
	}
	tr, _ := l.tree(l.see(l.at), false)
	if k := tr.Kids; len(k) == 1 && k[0].Kind == "waits" {
		return errors.New(k[0].Text)
	}
	wd, _ := os.Getwd()
	texts := map[string][]string{}
	var walk func(ns []*outline.Node, depth int, after string)
	walk = func(ns []*outline.Node, depth int, after string) {
		for i, n := range ns {
			next := after
			if i+1 < len(ns) {
				next = ns[i+1].ID
			}
			id := n.ID
			if lenses[l.lens].typed {
				id = spanned(texts, id, next)
			}
			text, _, _ := strings.Cut(n.Text, "\n")
			fmt.Fprintf(w, "%s: %s%s\n", rel(wd, id),
				strings.Repeat("  ", depth), text)
			walk(n.Kids, depth+1, next)
		}
	}
	walk(tr.Kids, 0, "")
	return nil
}

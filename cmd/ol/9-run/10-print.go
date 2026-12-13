// print writes the lens's tree once as text, for -p, as the tests read a tree
// (`cmd/ol/test/lens_test.go:/func seen/`), each id a path from the folder ol
// runs in; a picture is written as the runes it is drawn in.
func (l *lensing) print(w io.Writer) error {
	if l.at == "" {
		l.at, _ = os.Getwd()
	}
	tr, _ := l.tree(l.see(l.at), false)
	if k := tr.Kids; len(k) == 1 && k[0].Kind == "waits" {
		return errors.New(k[0].Text)
	}
	if tr.Kind == "picture" {
		f, err := picture.New(tr.Kids)
		if err != nil {
			return err
		}
		for _, line := range f.Runes() {
			fmt.Fprintln(w, line)
		}
		return nil
	}
	wd, _ := os.Getwd()
	var walk func(ns []*outline.Node, depth int)
	walk = func(ns []*outline.Node, depth int) {
		for _, n := range ns {
			text, _, _ := strings.Cut(n.Text, "\n")
			fmt.Fprintf(w, "%s%s %s   %s\n",
				strings.Repeat("  ", depth), n.Kind, text,
				rel(wd, n.ID))
			walk(n.Kids, depth+1)
		}
	}
	walk(tr.Kids, 0)
	return nil
}

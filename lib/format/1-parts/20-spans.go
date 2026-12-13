// spans gives each part but a code its runs, unless it has them, as a
// numbered item does (numbered).
func spans(ns []*outline.Node) {
	for _, n := range ns {
		if n.Kind != "code" && n.Runs == nil {
			n.Text, n.Runs = runs(n.Text)
		}
		spans(n.Kids)
	}
}

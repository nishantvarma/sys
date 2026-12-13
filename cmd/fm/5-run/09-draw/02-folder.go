// folder is the folder fm stands in as a node, its rows its children, and
// where you were beside it (was); how it looks is the view's. A row cut says
// so in the place of its facts, for it is about to move.
func (m *fm) folder() *outline.Node {
	n := &outline.Node{ID: m.cwd, Kind: "folder", Text: m.cwd,
		Tags: m.was()}
	for i, f := range m.files {
		tags := facts(f)
		if m.cutting && slices.Contains(m.clip, f.path) {
			tags = []string{"cut"}
		}
		n.Kids = append(n.Kids, &outline.Node{
			ID:   id(m.cwd, f.name),
			Kind: kind(f),
			Text: f.name,
			Tags: tags,
			Cur:  i == m.idx,
			Sel:  m.sel[f.path],
		})
	}
	return n
}

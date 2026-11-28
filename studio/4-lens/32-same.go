// same is whether two trees say the same: each node's id, kind, text,
// selection, tags and runs, and its parts in turn, whatever the cursor,
// which a lens marks again.
func same(a, b *outline.Node) bool {
	if a.ID != b.ID || a.Kind != b.Kind || a.Text != b.Text ||
		a.Sel != b.Sel || !slices.Equal(a.Tags, b.Tags) ||
		len(a.Runs) != len(b.Runs) || len(a.Kids) != len(b.Kids) {
		return false
	}
	for i := range a.Runs {
		if !same(a.Runs[i], b.Runs[i]) {
			return false
		}
	}
	for i := range a.Kids {
		if !same(a.Kids[i], b.Kids[i]) {
			return false
		}
	}
	return true
}

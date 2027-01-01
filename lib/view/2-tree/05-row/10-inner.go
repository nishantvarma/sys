// inner is the first row under part n, as it shows, that is a place of its
// own, for a func's comment has the func's; nil for none.
func (v *Term) inner(n *tree.Node) *tree.Node {
	for _, k := range v.under(n) {
		if k.ID != n.ID {
			return k
		}
	}
	return nil
}

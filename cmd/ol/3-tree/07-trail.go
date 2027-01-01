// trail is the way down to the node named id: the part it is in at each level,
// from the top, and it last; nil for none.
func trail(ns []*tree.Node, id string) []*tree.Node {
	for _, n := range ns {
		if n.ID == id {
			return []*tree.Node{n}
		}
		if way := trail(n.Kids, id); way != nil {
			return append([]*tree.Node{n}, way...)
		}
	}
	return nil
}

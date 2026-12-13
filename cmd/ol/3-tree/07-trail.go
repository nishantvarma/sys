// trail is the way down to the node named id: the part it is in at each level,
// from the top, and it last; nil for none.
func trail(ns []*outline.Node, id string) []*outline.Node {
	for _, n := range ns {
		if n.ID == id {
			return []*outline.Node{n}
		}
		if way := trail(n.Kids, id); way != nil {
			return append([]*outline.Node{n}, way...)
		}
	}
	return nil
}

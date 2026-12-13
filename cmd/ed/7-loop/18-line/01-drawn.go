// drawn is a line as ed drew it last: its row, and the node of that row with
// no mark in it.
type drawn struct {
	row  []rune
	node *outline.Node
}

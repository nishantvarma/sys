// drawn is a line as ed drew it last: its row, and the node of that row with
// no mark in it.
type drawn struct {
	row  []rune
	node *outline.Node
}

// of is whether d was drawn of row. No row is written in place (snapshot), so
// the same runes at the same address are the same line.
func (d drawn) of(row []rune) bool {
	return len(d.row) == len(row) &&
		(len(row) == 0 || &d.row[0] == &row[0])
}

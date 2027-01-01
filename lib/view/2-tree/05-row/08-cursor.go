// cursor is the row the cursor is on: the one a move went to till the program
// draws it there (behind), else the row of the part the program drew it on,
// else the first, so that a row is lit wherever a key acts on one; nil for no
// rows.
func (v *Term) cursor(rows []*tree.Node) *tree.Node {
	if v.cur != "" {
		for _, r := range rows {
			if r.ID == v.cur {
				return r
			}
		}
	}
	if c := v.marked(); c != nil {
		return v.rowOf(c)
	}
	if len(rows) > 0 {
		return rows[0]
	}
	return nil
}

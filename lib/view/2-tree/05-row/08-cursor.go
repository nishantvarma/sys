// cursor is the row the cursor is on: the one a move went to till the program
// draws it there (behind), else the row of the part the program drew it on;
// nil for none.
func (v *Term) cursor(rows []*outline.Node) *outline.Node {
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
	return nil
}

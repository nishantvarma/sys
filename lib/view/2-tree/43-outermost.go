// outermost is whether out has nowhere to go in an outline: the cursor is on a
// top row that shows no less. The program takes it there, as ol does, to leave
// for fm.
func (v *Term) outermost() bool {
	if v.last == nil || !v.isOutline() {
		return false
	}
	rows := v.rows()
	if len(rows) == 0 {
		return true
	}
	n := rows[v.curRow(rows)]
	return v.up[n] == v.last && !v.cuts(n) && !v.shuts(n)
}

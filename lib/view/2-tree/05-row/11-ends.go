// ends is whether → or ← has nowhere to go in an outline: in, on a row with
// nothing more to show and no row under it; out, on a top row that shows no
// less. The program takes it there, as ol does, to open the row, or to leave
// for fm.
func (v *Term) ends(key string) bool {
	if v.last == nil || !v.isOutline() ||
		key != tty.KRight && key != tty.KLeft {
		return false
	}
	rows := v.rows()
	if len(rows) == 0 {
		return key == tty.KLeft
	}
	n := rows[v.curRow(rows)]
	if key == tty.KRight {
		return !v.isFolded(n) && v.inner(n) == nil &&
			(v.isWhole(n) || !v.hides(n))
	}
	return v.up[n] == v.last && !v.cuts(n) && !v.shuts(n)
}

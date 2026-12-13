// fold is the act of → and ←. In shows the part more, or goes in to its first
// row; out shows it less, or goes out to the part it is under. On a top row
// that shows no less, out is the program's (outermost). It says the row the
// cursor goes to; moved is false when it stays.
func fold(in bool) func(v *Term, _ string) (string, bool) {
	return func(v *Term, _ string) (string, bool) {
		rows := v.rows()
		if len(rows) == 0 {
			return "", false
		}
		n := rows[v.curRow(rows)]
		up := v.up[n]
		switch {
		case in:
			if !v.more(n) && len(v.under(n)) > 0 {
				return v.under(n)[0].ID, true
			}
		case v.less(n):
		case up != v.last:
			v.less(up)
			return up.ID, true
		}
		return "", false
	}
}

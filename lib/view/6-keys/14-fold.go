// fold is the act of → and ←. In shows the part more, or goes in to its first
// row; out shows one that holds others less, or goes out to the part it is
// under, which stays as it is. In on a row with nothing more to show, and out
// on a top row that shows no less, are the program's (ends).
func fold(in bool) act {
	return func(v *Term, _ string) (string, bool) {
		rows := v.rows()
		if len(rows) == 0 {
			return "", false
		}
		n := rows[v.curRow(rows)]
		up := v.up[n]
		switch {
		case in:
			if k := v.inner(n); !v.more(n) && k != nil {
				return k.ID, true
			}
		case !v.less(n) && up != v.last:
			return up.ID, true
		}
		return "", false
	}
}

// move is the act of a key that moves the cursor among the rows shown, rows on
// and pages on, back where negative, at most to the first row or the last.
// Down passes the rows that have the address it is on, a func's comment say,
// for they are one place.
func move(rows, pages int) act {
	return func(v *Term, _ string) (string, bool) {
		if v.last == nil {
			return "", false
		}
		rs := v.rows()
		if len(rs) == 0 {
			return "", true
		}
		_, h := v.Size()
		top, foot := v.chrome(h)
		at := v.curRow(rs)
		i := at + rows + pages*max(1, h-top-foot-1)
		i = max(0, min(i, len(rs)-1))
		for i > at && i < len(rs)-1 && rs[i].ID == rs[at].ID {
			i++
		}
		return rs[i].ID, true
	}
}

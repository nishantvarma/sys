// move is the act of a key that moves the cursor among the rows shown, rows on
// and pages on, back where negative, at most to the first row or the last.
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
		i := v.curRow(rs) + rows + pages*max(1, h-top-foot-1)
		return rs[max(0, min(i, len(rs)-1))].ID, true
	}
}

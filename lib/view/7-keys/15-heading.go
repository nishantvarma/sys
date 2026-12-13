// heading is the act of { and }: the cursor goes to the row before its own,
// d -1, or after it, d 1, that holds rows, a part that folds, as ed's { and }
// go to the blank line before and the next, for a part that folds is an
// outline's paragraph: the render's section, the diff's section, file and
// hunk. It takes the rows shown, as / does; past the first or the last the
// cursor stays.
func heading(d int) func(v *Term, _ string) (string, bool) {
	return func(v *Term, _ string) (string, bool) {
		rows := v.rows()
		if len(rows) == 0 {
			return "", false
		}
		for i := v.curRow(rows) + d; i >= 0 && i < len(rows); i += d {
			if len(holds(rows[i])) > 0 {
				return rows[i].ID, true
			}
		}
		return "", false
	}
}

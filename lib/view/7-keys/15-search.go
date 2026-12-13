// search is the act of /, n and N: the first row past the cursor's, d rows a
// step, round past either end, that holds what / searched for. / hands it the
// line it asked, which it keeps for n and N. The cursor stays where no row
// holds it.
func search(d int) func(v *Term, line string) (string, bool) {
	return func(v *Term, line string) (string, bool) {
		if line != "" {
			v.pat = line
		}
		rows := v.rows()
		at, n := v.curRow(rows), len(rows)
		for i := 1; v.pat != "" && i <= n; i++ {
			r := rows[((at+d*i)%n+n)%n]
			if strings.Contains(r.Text, v.pat) {
				return r.ID, true
			}
		}
		return "", false
	}
}

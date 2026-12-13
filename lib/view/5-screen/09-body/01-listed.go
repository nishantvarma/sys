// listed is the body as the folder's rows: as many lines as fit in room, the
// cursor's row in the middle when it can be, and a count of the rows that did
// not fit. An outline's parts have a blank line between those that stand apart
// (apart), and a leaf shown whole is set (inWhole).
func (v *Term) listed(w, room int) []line {
	rows := v.rows()
	cur, parts, here := v.curRow(rows), v.isOutline(), v.cursor(rows)
	type item struct{ row, h int } // a row and its lines; -1, a blank
	var items []item
	c, ch, total := 0, 1, 0 // the cursor's first line, its lines, all
	last := map[*outline.Node]*outline.Node{}
	at := v.factsAt(rows, w)
	for i, r := range rows {
		if p := last[v.up[r]]; parts && p != nil && v.apart(p, r) {
			items, total = append(items, item{-1, 1}), total+1
		}
		last[v.up[r]] = r
		h := 1
		if parts {
			h = len(v.lined(r, w, at, nil))
		}
		if i == cur {
			c, ch = total, h
		}
		items, total = append(items, item{i, h}), total+h
	}
	n := room
	if total > n {
		n--
	}
	n = max(0, n)
	off := max(0, min(c-max(0, n-ch+1)/2, total-n))
	var lines []line
	shown, y := 0, 0
	for _, it := range items {
		top := y
		if y += it.h; y <= off || top >= off+n {
			continue
		}
		ls := []line{blank(w)}
		if it.row >= 0 {
			ls = v.lined(rows[it.row], w, at, here)
			shown++
		}
		from, to := max(0, off-top), min(it.h, off+n-top)
		lines = append(lines, ls[from:to]...)
	}
	if total > n && room > 0 {
		lines = append(lines, more(len(rows)-shown, w))
	}
	return lines
}

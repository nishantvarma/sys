// fill sets words in lines, first fit, as nroff fills: the first line
// after head, the rest after hang, each ending before the word that would
// take it past right. No line may start as a mark does (starts): such a
// word goes down with the word before it, or, when that word is its line's
// first, stays, past right.
func fill(ws []string, head, hang string, right int) []string {
	var out []string
	pre, from := head, 0 // the line under way: its lead and first word
	w := width(pre + ws[0])
	for i := 1; i < len(ws); i++ {
		if w += 1 + width(ws[i]); w <= right {
			continue
		}
		k := i
		for k > from+1 && starts(ws[k:]) {
			k--
		}
		if starts(ws[k:]) {
			continue
		}
		out = append(out, pre+strings.Join(ws[from:k], " "))
		pre, from = hang, k
		w = width(pre + strings.Join(ws[k:i+1], " "))
	}
	return append(out, pre+strings.Join(ws[from:], " "))
}

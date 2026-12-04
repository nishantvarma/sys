// keyRows are the frame's keys as ` ? shows them, a row each, a key
// bold and what it does after it, in a column past the widest
func keyRows() []*strip {
	w := 0
	for _, k := range frameKeys {
		w = max(w, len([]rune(k[0])))
	}
	var rows []*strip
	for _, k := range frameKeys {
		row := (&strip{}).add(" "+k[0], "", "", true)
		rows = append(rows, row.pad(w+3, "").add(k[1], "", "", false))
	}
	return rows
}

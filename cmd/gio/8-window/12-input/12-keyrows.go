// keyRows are frameKeys as rows: the key in bold, then what it does, in a
// column past the widest key.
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

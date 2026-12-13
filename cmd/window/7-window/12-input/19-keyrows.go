// keyRows are frameKeys as rows: the key in bold, then what it does, in a
// column past the widest key.
func keyRows() []*strip {
	w := 0
	for _, b := range frameKeys {
		w = max(w, len([]rune(b.key)))
	}
	var rows []*strip
	for _, b := range frameKeys {
		row := (&strip{}).add(" "+b.key, "", "", true).pad(w+3, "")
		rows = append(rows, row.add(b.desc, "", "", false))
	}
	return rows
}

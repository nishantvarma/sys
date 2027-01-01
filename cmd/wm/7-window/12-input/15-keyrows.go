// keyRows are windowKeys as rows, as wm -k prints them: the key, then what
// it does, in a column past the widest key.
func keyRows() (rows []string) {
	w := 0
	for _, b := range windowKeys() {
		w = max(w, len([]rune(b.key)))
	}
	for _, b := range windowKeys() {
		rows = append(rows, fmt.Sprintf("%-*s  %s", w, b.key, b.desc))
	}
	return rows
}

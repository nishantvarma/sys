// said is verbs for -v (outline.Verbs), each with what its key's help says.
func said() [][3]string {
	var rows [][3]string
	for _, v := range verbs() {
		for _, b := range normalKeys() {
			if b.key == v.key {
				rows = append(rows,
					[3]string{v.key, v.verb, b.desc})
			}
		}
	}
	return rows
}

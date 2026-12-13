// Keys are the view's own keys on a tree of kind, for a program's help to list
// before its own, so that every help says them from one table.
func Keys(kind string) [][2]string {
	var keys [][2]string
	for _, b := range bindings(kind) {
		keys = append(keys, [2]string{b.key, b.desc})
	}
	return keys
}

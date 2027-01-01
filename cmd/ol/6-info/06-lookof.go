// lookOf is the lens the verb with that key turns to, as c says it (verb). ol
// reads it where the verb is picked, so no name of a do can pass for a lens.
func lookOf(at, key string) string {
	vs, _ := verbsOf(at)
	for _, v := range vs {
		if v.key == key {
			return v.look
		}
	}
	return ""
}

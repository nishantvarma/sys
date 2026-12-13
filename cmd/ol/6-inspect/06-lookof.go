// lookOf is the lens a verb's row turns to, as c says it, the fifth field of
// c -v, or none where the verb is a do (`sh/c:/-v prints/`). ol reads it where
// the verb is picked, so no name of a do can pass for a lens.
func lookOf(at, key string) string {
	out, _ := exec.Command("c", "-v", at).Output()
	for _, row := range strings.Split(string(out), "\n") {
		if f := strings.Fields(row); len(f) == 5 && f[1] == key &&
			f[4] != "-" {
			return f[4]
		}
	}
	return ""
}

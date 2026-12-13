// Address cuts an address back into its path and line, as At made it:
// a/b:12 is line 12 of a/b, and :12 is line 12 of a buffer with no file.
// An id with no line above 0 after its last colon is a path alone, with
// line 0.
func Address(id string) (string, int) {
	if i := strings.LastIndex(id, ":"); i >= 0 {
		if n, err := strconv.Atoi(id[i+1:]); err == nil && n > 0 {
			return id[:i], n
		}
	}
	return id, 0
}

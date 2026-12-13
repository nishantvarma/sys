// Address cuts an address back into its path and line, as At made it:
// a/b:12 is line 12 of a/b, and :12 is line 12 of a buffer with no file. Of
// several lines it is the first (Lines). An id with no line above 0 after its
// last colon is a path alone, with line 0.
func Address(id string) (string, int) {
	path, from, _ := Lines(id)
	return path, from
}

// Lines cuts an address into its path and its lines, the first and the last:
// a/b:12,14 is lines 12 to 14 of a/b, and a/b:12 is 12 to 12. With no lines,
// or none that run forward from 1, the id is a path alone, with 0 and 0.
func Lines(id string) (string, int, int) {
	i := strings.LastIndex(id, ":")
	if i < 0 {
		return id, 0, 0
	}
	first, last, several := strings.Cut(id[i+1:], ",")
	if !several {
		last = first
	}
	from, err := strconv.Atoi(first)
	to, bad := strconv.Atoi(last)
	if err != nil || bad != nil || from < 1 || to < from {
		return id, 0, 0
	}
	return id[:i], from, to
}

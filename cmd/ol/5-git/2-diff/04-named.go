// named is the path a diff's first line, diff --git a/note b/note, names:
// either half, for with no renames both name one file, from the top, past its
// prefix, unquoted where git quoted it.
func named(l string) string {
	s := strings.TrimPrefix(l, "diff --git ")
	s = s[:len(s)/2]
	if q, err := strconv.Unquote(s); err == nil {
		s = q
	}
	return s[2:]
}

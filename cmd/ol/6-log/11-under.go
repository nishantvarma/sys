// under is where path is in the repository at top, from it, as git names it:
// the path its links lead to, or the path itself where it is gone, whose
// history stays; "." for the top.
func under(top, path string) string {
	at, err := filepath.EvalSymlinks(path)
	if err != nil {
		at = path
	}
	in, _ := filepath.Rel(top, at)
	return in
}

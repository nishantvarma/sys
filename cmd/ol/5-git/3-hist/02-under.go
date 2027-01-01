// under is where path is in the repository at top, from it, as git names it:
// the path its links lead to, or, where it is gone, whose history stays, or a
// link out of the repository, the path itself; "." for the top.
func under(top, path string) string {
	at, err := filepath.EvalSymlinks(path)
	in, _ := filepath.Rel(top, at)
	if err != nil || !filepath.IsLocal(in) {
		at, _ = filepath.EvalSymlinks(filepath.Dir(path))
		in, _ = filepath.Rel(top, filepath.Join(at,
			filepath.Base(path)))
	}
	return in
}

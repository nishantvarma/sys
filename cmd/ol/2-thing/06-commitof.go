// commitOf is the repository and the hash in a commit's address, repo:hash, as
// c holds one (`sh/c:/repo:hash, a commit/`), or none in any other's.
func commitOf(at string) (repo, hash string) {
	i := strings.LastIndex(at, ":")
	if i < 0 || len(at[i+1:]) < 40 ||
		strings.Trim(at[i+1:], "0123456789abcdef") != "" {
		return "", ""
	}
	if fi, err := os.Stat(at[:i]); err != nil || !fi.IsDir() {
		return "", ""
	}
	return at[:i], at[i+1:]
}

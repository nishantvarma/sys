// commitOf is the repository and the hash in a commit's address, repo:hash, as
// c holds one (`sh/c:/repo:hash, a commit/`), or none in any other's.
func commitOf(at string) (repo, hash string) {
	i := strings.LastIndex(at, ":")
	if i < 0 || !regexp.MustCompile("^[0-9a-f]{40,}$").MatchString(
		at[i+1:]) {
		return "", ""
	}
	if fi, err := os.Stat(at[:i]); err != nil || !fi.IsDir() {
		return "", ""
	}
	return at[:i], at[i+1:]
}

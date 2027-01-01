// there is whether an address still names something: a url does, and a path
// does while it exists, or what it is a line or a commit of.
func there(at string) bool {
	if !filepath.IsAbs(at) {
		return at != ""
	}
	_, whole := os.Stat(at)
	_, of := os.Stat(at[:max(0, strings.LastIndex(at, ":"))])
	return whole == nil || of == nil
}

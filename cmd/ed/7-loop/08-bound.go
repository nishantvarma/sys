// bound is what a verb asks for, or false for one ed has not. A key's act is
// its mode's to find.
func bound(verb string) (saying, bool) {
	for _, s := range sayings() {
		if s.verb == verb {
			return s, true
		}
	}
	return saying{}, false
}

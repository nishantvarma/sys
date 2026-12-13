// lensNamed finds a lens by its name.
func lensNamed(s string) (lens, int, bool) {
	for i, l := range lenses {
		if l.name == s {
			return l, i, true
		}
	}
	return lens{}, 0, false
}

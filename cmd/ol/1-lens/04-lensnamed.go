// lensNamed is the place of the lens named s among lenses, -1 for none.
func lensNamed(s string) int {
	return slices.IndexFunc(lenses, func(ln lens) bool {
		return ln.name == s
	})
}

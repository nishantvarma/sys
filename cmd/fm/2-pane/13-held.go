// held is whether an ed holds one of paths unsaved, or a file in one, and says
// so: to remove or to move it would lose a text or part it from its file, so
// the words refuse it too (`sh/nouns:/ed holds it unsaved/`).
func (m *fm) held(paths ...string) bool {
	for _, f := range state.Unsaved(m.win) {
		for _, p := range paths {
			if f == p || strings.HasPrefix(f, p+"/") {
				m.flash("ed holds it unsaved: " +
					filepath.Base(f))
				return true
			}
		}
	}
	return false
}

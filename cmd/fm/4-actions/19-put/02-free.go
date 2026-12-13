// free is where src can go here: under its own name or, while that is taken,
// the one you type. It is "" when you type none, and for a folder put in
// itself, of which cp would leave half a copy.
func (m *fm) free(src string) string {
	name := filepath.Base(src)
	for exists(filepath.Join(m.cwd, name)) {
		name = m.ask(name+" is here, name: ", name)
		if name == "" {
			return ""
		}
	}
	dst := filepath.Join(m.cwd, name)
	if under(dst, src) {
		m.flash("it cannot hold itself: " + filepath.Base(src))
		return ""
	}
	return dst
}

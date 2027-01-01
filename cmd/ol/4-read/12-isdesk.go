// isDesk is whether a note is a desk's text (`lib/desk/README.md`),
// or the one before it, in gone.
func isDesk(note string) bool {
	in, name := filepath.Dir(note), filepath.Base(note)
	return in == state.Path("desk", "") ||
		filepath.Dir(in) == state.Path("gone", "") && name == "desk"
}

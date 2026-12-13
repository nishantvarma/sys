// Was is what stands beside a tree (Node.Tags) that you came to from the
// address at: the key that goes back, and what the place is called, - a.md:11,
// a url whole, and a commit by its hash as git shortens it. It is nothing
// where you came from none, or where that is gone (there).
func Was(at string) []string {
	if !there(at) {
		return nil
	}
	name := at
	if filepath.IsAbs(at) {
		name = filepath.Base(at)
		i := strings.LastIndex(name, ":")
		if i > 0 && len(name)-i == 41 {
			name = name[:i+8]
		}
	}
	return []string{"- " + name}
}

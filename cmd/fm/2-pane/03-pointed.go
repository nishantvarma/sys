// pointed is where cur points, asked of c rather than read, for c owns where
// cur is kept and answers the cwd when nothing is set. So fm started with
// no argument opens on cur's row, in the folder that holds it, or in the
// cwd, a place and not a row, as where cur is a url or a commit.
func pointed() (path string, row bool) {
	out, err := exec.Command("c").Output()
	p := strings.TrimSpace(string(out))
	if err != nil || !filepath.IsAbs(p) || state.Same(p, ".") {
		return ".", false
	}
	return p, true
}

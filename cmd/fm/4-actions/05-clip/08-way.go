// way is the way from here to p, by where their folders are, for a link may
// lead to either, and .. is no way back over one. p itself may be a link, and
// stays one.
func (m *fm) way(p string) string {
	here, _ := filepath.EvalSymlinks(m.cwd)
	dir, _ := filepath.EvalSymlinks(filepath.Dir(p))
	way, err := filepath.Rel(here, filepath.Join(dir, filepath.Base(p)))
	if err != nil {
		return p
	}
	return way
}

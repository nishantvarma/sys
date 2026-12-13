// facts are what fm says beside an entry. A folder has none, for counting
// what it holds would read each folder shown.
func facts(f entry) []string {
	switch {
	case f.link:
		if t, err := os.Readlink(f.path); err == nil {
			return []string{"→ " + t}
		}
		return nil
	case f.dir:
		return nil
	}
	return []string{fmt.Sprintf("%5s %3s", size(f.size),
		age(time.Since(f.mod)))}
}

// where is the buffer's path as an address starts: absolute, as cur's is,
// whatever path ed was given, or empty for no file.
func (e *editor) where() string {
	if e.b.path == "" {
		return ""
	}
	if p, err := filepath.Abs(e.b.path); err == nil {
		return p
	}
	return e.b.path
}

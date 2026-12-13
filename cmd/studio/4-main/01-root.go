// root is sys's folder, the one above the bin/ studio is in.
func root() string {
	p, err := os.Executable()
	if err == nil {
		p, err = filepath.EvalSymlinks(p)
	}
	if err != nil {
		return "."
	}
	return filepath.Dir(filepath.Dir(p))
}

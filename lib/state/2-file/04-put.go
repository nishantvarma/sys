// Put writes b to a state file: to a file beside its folder, then renamed into
// it, so that a reader never meets half of one, and who watches the folder
// (sys/watch) wakes once for it.
func Put(p string, b []byte) error {
	dir := filepath.Dir(p)
	if err := os.MkdirAll(dir, 0o755); err != nil {
		return err
	}
	tmp := dir + "." + filepath.Base(p) + "." + strconv.Itoa(os.Getpid())
	if err := os.WriteFile(tmp, b, 0o644); err != nil {
		return err
	}
	return os.Rename(tmp, p)
}

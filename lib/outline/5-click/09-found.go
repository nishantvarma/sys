// found is the full path of the file name names from the file at path. A
// name is looked up in the file's folder, and a path in each folder above
// it too, the nearest winning, so that a path from the root of a tree
// opens from any file in it. A bare name is looked up beside the file
// only, for above it most words name some folder. found is empty when name
// names none there, or is an absolute path.
func found(path, name string) string {
	if name == "" || filepath.IsAbs(name) {
		return ""
	}
	for dir := filepath.Dir(path); ; dir = filepath.Dir(dir) {
		p := filepath.Join(dir, name)
		if _, err := os.Stat(p); err == nil {
			return p
		}
		if dir == filepath.Dir(dir) || !strings.Contains(name, "/") {
			return ""
		}
	}
}

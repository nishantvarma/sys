// load reads the file at path, or is the empty buffer of one not there yet, as
// of no path.
func load(path string) (*buffer, error) {
	b := &buffer{path: path, lines: [][]rune{{}}}
	data, err := os.ReadFile(path)
	if errors.Is(err, os.ErrNotExist) {
		return b, nil
	}
	if err != nil {
		return nil, err
	}
	b.disk = sha256.Sum256(data)
	b.bound = syscall.Access(path, 2) != nil // W_OK
	b.lines = parsed(data)
	return b, nil
}

func load(path string) (*buffer, error) {
	b := &buffer{path: path, lines: [][]rune{{}}}
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return b, nil // new file
		}
		return nil, err
	}
	b.disk = sha256.Sum256(data)
	b.bound = syscall.Access(path, 2) != nil // W_OK
	b.lines = parsed(data)
	return b, nil
}

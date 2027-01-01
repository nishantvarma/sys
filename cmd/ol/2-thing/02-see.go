func (l *lensing) see(at string) thing {
	if repo, hash := commitOf(at); hash != "" {
		return thing{at: at, path: repo, dir: true, commit: hash}
	}
	path, _ := tree.Address(at)
	th := thing{at: at, path: path, held: l.held(path)}
	if fi, err := os.Stat(path); err == nil && fi.IsDir() {
		th.dir = true
		return th
	}
	b, err := tree.File(path)
	if err != nil {
		th.why = err
		return th
	}
	th.note, th.text = path, b
	if held, ok := th.held[path]; ok {
		th.text = held
	}
	return th
}

func (l *lensing) see(at string) thing {
	if repo, hash := commitOf(at); hash != "" {
		return thing{at: at, path: repo, dir: true, commit: hash}
	}
	path, _ := outline.Address(at)
	th := thing{at: at, path: path}
	if fi, err := os.Stat(path); err == nil && fi.IsDir() {
		th.dir = true
		th.note, th.text, th.held = l.noted(path)
		return th
	}
	b, err := outline.File(path)
	if err != nil {
		th.why = err
		return th
	}
	th.note, th.text = path, b
	if _, held, ok := l.noted(path); ok {
		th.text, th.held = held, true
	}
	return th
}

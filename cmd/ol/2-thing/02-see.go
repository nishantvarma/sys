func (l *lensing) see(at string) thing {
	if repo, hash := commitOf(at); hash != "" {
		return thing{at: at, path: repo, dir: true, commit: hash}
	}
	path, _ := outline.Address(at)
	th := thing{at: at, path: path}
	fi, err := os.Stat(path)
	if err == nil && fi.IsDir() {
		th.dir = true
		th.note, th.text, th.held = l.noted(path)
		return th
	}
	note, _, ok := outline.Note(at)
	if !ok {
		th.why = errors.New("no note to read here")
		if err != nil {
			th.why = err
		} else if _, err := outline.File(path); err != nil {
			th.why = err
		}
		return th
	}
	if _, b, ok := l.noted(note); ok {
		th.note, th.text, th.held = note, b, true
		return th
	}
	b, err := outline.File(note)
	if err != nil {
		th.why = err
		return th
	}
	th.note, th.text = note, b
	return th
}

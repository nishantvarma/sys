func entryOf(dir string, e os.DirEntry) entry {
	p := filepath.Join(dir, e.Name())
	f := entry{name: e.Name(), path: p, dir: e.IsDir(),
		link: e.Type()&os.ModeSymlink != 0}
	f.bad = f.link && !exists(p)
	if f.dir || f.link {
		return f
	}
	if fi, err := e.Info(); err == nil {
		f.exec = fi.Mode()&0o111 != 0
		f.size, f.mod = fi.Size(), fi.ModTime()
	}
	return f
}

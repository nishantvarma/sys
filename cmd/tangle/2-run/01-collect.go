err := filepath.WalkDir(
	".",
	func(path string, d os.DirEntry, err error) error {
		if err != nil {
			return err
		}
		// a folder whose name has no number (testdata, test,
		// a tree of its own) is no part of the tree
		name := d.Name()
		numbered := name[0] >= '0' && name[0] <= '9'
		if d.IsDir() && path != "." && !numbered {
			return filepath.SkipDir
		}
		if d.IsDir() || !numbered ||
			!strings.HasSuffix(name, ".go") {
			return nil
		}
		// the key is the path without digit prefixes:
		// 2-run/01-collect.go -> run/collect
		segs := strings.Split(
			strings.TrimSuffix(path, ".go"), "/")
		for i, s := range segs {
			segs[i] = strings.TrimPrefix(
				strings.TrimLeft(s, "0123456789"), "-")
		}
		key := strings.Join(segs, "/")
		body, err := os.ReadFile(path)
		if err != nil {
			return err
		}
		if _, dup := chunks[key]; dup {
			return fmt.Errorf(
				"duplicate chunk %q at %s", key, path)
		}
		chunks[key] = chunk{path: path, body: string(body)}
		return nil
	})
check(err)

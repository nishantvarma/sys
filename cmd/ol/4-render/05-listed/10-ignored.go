// ignored is what git ignores in the folder dir, by path: a file, or a folder
// of nothing else as one, as tree --gitignore left them out for sh/outline,
// which the render replaced; dir itself where git ignores it whole, so that
// what was asked for shows; none outside a repository.
func ignored(dir string) map[string]bool {
	out, _ := git(dir, "", "ls-files", "--others", "--ignored",
		"--exclude-standard", "--directory", "-z")
	is := map[string]bool{}
	for _, name := range strings.Split(string(out), "\x00") {
		if name != "" {
			is[filepath.Join(dir, name)] = true
		}
	}
	return is
}

// apply runs git at top on what way ends in, as part reads it, the act of s,
// u and X: a hunk, or a line, by its patch (patch) given to git apply with
// hunk, its flags; a file, or each file in a section, its paths given to
// files, a git command and its flags, past --.
func apply(top string, way []*outline.Node, paths []string, at int,
	hunk []string, files ...string) error {
	if len(way) == 3 {
		p, err := patch(top, paths[0], at, way[0].ID == "staged")
		if err != nil {
			return err
		}
		_, err = git(top, p, hunk...)
		return err
	}
	_, err := git(top, "", slices.Concat(files, []string{"--"}, paths)...)
	return err
}

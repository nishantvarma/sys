// toGone puts paths in gone (`sh/take`), or, with copied, a copy of each that
// is a file, for git to change the file itself.
func toGone(copied bool, paths []string) error {
	args := paths
	if copied {
		args = nil
		for _, p := range paths {
			fi, err := os.Lstat(p)
			if err == nil && fi.Mode().IsRegular() {
				args = append(args, "-c", p)
			}
		}
	}
	if len(args) == 0 {
		return nil
	}
	out, err := exec.Command("take", args...).CombinedOutput()
	if err != nil {
		return errors.New(cmp.Or(strings.TrimSpace(string(out)),
			err.Error()))
	}
	return nil
}

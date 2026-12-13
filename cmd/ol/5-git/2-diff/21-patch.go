// patch is the hunk of a file's diff that starts at line at, as git apply
// takes it: the file's header, then the hunk, less a mode change, which is no
// hunk's, as git add -p asks it apart. It is the staged diff against the last
// commit, else the file's against the staged.
func patch(top, path string, at int, staged bool) (string, error) {
	args := append(slices.Clone(diffArgs), "--", path)
	if staged {
		args = append(slices.Clone(diffArgs), "--cached", "--", path)
	}
	out, err := git(top, "", args...)
	if err != nil {
		return "", err
	}
	var head, lines []string
	in, past := false, false // in the hunk asked for; past the header
	for _, l := range strings.Split(strings.TrimSuffix(string(out), "\n"),
		"\n") {
		if strings.HasPrefix(l, "@@") {
			in, past = hunk(l) == at, true
		}
		switch {
		case !past && (strings.HasPrefix(l, "old mode ") ||
			strings.HasPrefix(l, "new mode ")):
		case !past:
			head = append(head, l)
		case in:
			lines = append(lines, l)
		}
	}
	if len(lines) == 0 {
		return "", errors.New("the hunk is gone; look again")
	}
	return strings.Join(append(head, lines...), "\n") + "\n", nil
}

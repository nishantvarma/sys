// git runs git in dir with in as its input and returns what it prints, or,
// when it fails, the first line of its why. A path is a name, never a
// pattern, so that X on a file named a* or [id].tsx cleans that file alone.
func git(dir, in string, args ...string) ([]byte, error) {
	c := exec.Command("git", append([]string{"--literal-pathspecs", "-C",
		dir}, args...)...)
	c.Stdin = strings.NewReader(in)
	out, err := c.Output()
	if ee, ok := err.(*exec.ExitError); ok {
		why, _, _ := strings.Cut(strings.TrimSpace(string(ee.Stderr)),
			"\n")
		return nil, errors.New(why)
	}
	return out, err
}

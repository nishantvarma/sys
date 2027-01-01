// Python reads Python source as its classes and defs, as Go reads Go, with
// Python's own ast, by a script (`lib/lang/3-python/03-script.py`). When it
// fails, the last line of its error says why.
func Python(r io.Reader, id string) ([]*tree.Node, error) {
	c := exec.Command("python3", "-c", script, id)
	c.Stdin = r
	out, err := c.Output()
	if ee, ok := err.(*exec.ExitError); ok {
		why := strings.TrimSpace(string(ee.Stderr))
		return nil, errors.New(why[strings.LastIndex(why, NL)+1:])
	}
	if err != nil {
		return nil, err
	}
	var parts []*tree.Node
	err = json.Unmarshal(out, &parts)
	return parts, err
}

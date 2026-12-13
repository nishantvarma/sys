// python reads a Python file's parts with Python's own ast, by the script ol
// carries (`cmd/ol/4-render/07-python/03-script.py`). When it fails, the
// last line of its error says why.
func python(r io.Reader, id string) ([]*outline.Node, error) {
	c := exec.Command("python3", "-c", pythonScript, id)
	c.Stdin = r
	out, err := c.Output()
	if ee, ok := err.(*exec.ExitError); ok {
		why := strings.TrimSpace(string(ee.Stderr))
		return nil, errors.New(why[strings.LastIndex(why, "\n")+1:])
	}
	if err != nil {
		return nil, err
	}
	var parts []*outline.Node
	err = json.Unmarshal(out, &parts)
	return parts, err
}

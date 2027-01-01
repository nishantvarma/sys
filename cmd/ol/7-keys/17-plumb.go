// plumb hands addr to click, which opens what it names, as a right click does
// in any tab (`doc/design/mouse.md`), and is what click says where it does
// not. What it started may hold its output, and is not waited for.
func plumb(addr string) string {
	c := exec.Command("click", addr)
	c.WaitDelay = time.Second
	out, err := c.CombinedOutput()
	if _, failed := err.(*exec.ExitError); failed {
		return strings.TrimSpace(string(out))
	}
	return ""
}

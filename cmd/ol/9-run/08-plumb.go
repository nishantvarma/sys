// plumb hands addr to p, which opens what it names, as a right click does in
// any pane (`doc/design/mouse`).
func plumb(addr string) {
	c := exec.Command("p", addr)
	if c.Start() == nil {
		go c.Wait() // reaped
	}
}

// send hands an address to the shell at its prompt (p -a), and does not wait.
// A node that names no place (outline.Placed) is not sent.
func send(id string) {
	if !outline.Placed(id) {
		return
	}
	c := exec.Command("p", "-a", id)
	if c.Start() == nil {
		go c.Wait() // reaped, as fm's detach does
	}
}

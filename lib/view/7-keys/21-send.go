// send hands an address to the shell at its prompt (click -a), and does not
// wait. A node that names no place (outline.Placed) is not sent.
func send(id string) {
	if !outline.Placed(id) {
		return
	}
	outline.Start(exec.Command("click", "-a", id))
}

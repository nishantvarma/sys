// plumb hands addr to click, which opens what it names, as a right click does
// in any pane (`doc/design/mouse.md`).
func plumb(addr string) {
	outline.Start(exec.Command("click", addr))
}

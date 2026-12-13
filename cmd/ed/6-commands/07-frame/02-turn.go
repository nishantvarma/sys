// turn runs l on word, last or a tab's name, as a right click runs p
// (`cmd/ed/4-view/23-plumb.go`). It tells l the slot, which a host down a
// pipe, such as gio's window, has no pane to say.
func (e *editor) turn(word string) {
	c := exec.Command("l", word)
	c.Env = append(os.Environ(), "STUDIO="+e.slot)
	if c.Start() == nil {
		go c.Wait() // reaped, as fm's detach does
	}
}

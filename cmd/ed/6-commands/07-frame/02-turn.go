// turn runs fr tab on word, last or a tab's name. It tells fr the slot, which
// a host down a pipe, such as gio's window, has no pane to say.
func (e *editor) turn(word string) {
	c := exec.Command("fr", "tab", word)
	c.Env = append(os.Environ(), "FR="+e.slot)
	if c.Start() == nil {
		go c.Wait() // reaped, as fm's detach does
	}
}

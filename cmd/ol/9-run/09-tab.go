// tab runs l on word, last or a tab's name, as ed's Tab and q do
// (`cmd/ed/6-commands/07-frame/02-turn.go`), for the lens knows no tabs. It
// tells l the lens's slot, which gio's window, a host down a pipe, has no pane
// to say.
func (l *lensing) tab(word string) {
	c := exec.Command("l", word)
	c.Env = append(os.Environ(), "STUDIO="+l.slot)
	if c.Start() == nil {
		go c.Wait() // reaped
	}
}

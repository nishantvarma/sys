// tab runs fr tab on word, last or a tab's name, as ed's Tab and q do
// (`cmd/ed/6-commands/07-frame/03-turn.go`), for the lens knows no tabs. It
// tells fr the lens's slot, which sys's window, a host down a pipe, has no
// pane to say.
func (l *lensing) tab(word string) {
	c := exec.Command("fr", "tab", word)
	c.Env = append(os.Environ(), "FR="+l.slot)
	outline.Start(c)
}

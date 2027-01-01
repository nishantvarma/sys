// lose puts the text that ed holds unsaved, if it does, in gone, as X puts a
// file there (`sh/take`), and it is no more unsaved.
func (e *editor) lose() {
	e.losing.Lock()
	defer e.losing.Unlock()
	if _, err := os.Stat(e.text); err == nil {
		exec.Command("take", e.text).Run()
	}
}

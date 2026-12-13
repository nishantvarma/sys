// lose puts the text ed ends with unsaved in gone, as X puts a file there
// (`sh/take`), and takes the window's marks of it away.
func lose(unsaved, text string) {
	losing.Lock()
	defer losing.Unlock()
	if state.Read(unsaved) != "" {
		exec.Command("take", text).Run()
	}
	os.Remove(unsaved)
	os.Remove(text)
}

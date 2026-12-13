// hear takes back the text file that share wrote where another wrote it since,
// p at a prompt say (`sh/p`), as one change, which u undoes. So there is one
// copy of what is unsaved, and the shell changes it as ed does.
func (e *editor) hear() {
	if !e.marked || e.shared == [32]byte{} {
		return
	}
	data, err := os.ReadFile(e.text)
	if sum := sha256.Sum256(data); err != nil || sum == e.shared {
		return
	}
	e.b.snapshot(e.kept())
	e.b.replace(0, e.b.rows(), parsed(data))
	e.shared = sha256.Sum256(e.b.bytes())
	e.unkept, e.owed = true, e.mode == e.ins
	e.place(e.head())
}

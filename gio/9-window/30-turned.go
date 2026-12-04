// turned turns the tabs of a slot by words, as a key or a press on a tab
// line asks (turn): a word the window does not do has no one to answer
// here, so why goes where the window's errors go
func (v *window) turned(slot string, words ...string) {
	if _, err := v.s.turn(slot, words); err != nil {
		fmt.Fprintln(os.Stderr, "window:", err)
	}
}

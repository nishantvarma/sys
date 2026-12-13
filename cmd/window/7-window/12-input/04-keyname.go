// keyName is a key as tty names it for a program: ctrl and a letter as C- and
// the letter, and a named key with ctrl and shift as a terminal sends them
// (tty.Held); "" for one tty has no name for.
func keyName(k win.Key) string {
	if k.Ctrl && k.Name == "" {
		return "C-" + strings.ToLower(k.Text)
	}
	return tty.Held(k.Name, k.Ctrl, k.Shift)
}

// keyName is a key pressed as tty names it for a program: ctrl and a letter as
// C- and the letter, and a named key with ctrl and shift as a terminal sends
// them (tty.Held); "" for a key tty has no name for.
func keyName(e key.Event) string {
	ctrl := e.Modifiers.Contain(key.ModCtrl)
	if ctrl && len(e.Name) == 1 {
		return "C-" + strings.ToLower(string(e.Name))
	}
	return tty.Held(named[e.Name], ctrl, e.Modifiers.Contain(key.ModShift))
}

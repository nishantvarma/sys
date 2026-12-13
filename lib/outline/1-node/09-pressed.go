// Pressed is whether k is a key pressed, so one that may answer a program
// that waits for one. A resize, a wake among them, the eye coming or going,
// the mouse and a verb said in a message are not.
func (k Key) Pressed() bool {
	return k.Node == "" && k.Verb == "" && !slices.Contains(
		[]string{tty.KResize, tty.KFocus, tty.KBlur, tty.KMouseUp},
		k.Name)
}

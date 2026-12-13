func (v *term) Copy(text string) error {
	return tty.Put(tty.Clipboard, text)
}

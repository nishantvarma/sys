// Copy puts text on X's clipboard.
func (v *Term) Copy(text string) error {
	return tty.Put(tty.Clipboard, text)
}

// Forget has the next frame written whole: the screen is no longer what
// Frame left on it.
func (t *Term) Forget() { t.frame = nil }

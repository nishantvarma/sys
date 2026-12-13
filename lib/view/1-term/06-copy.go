// Copy puts text on X's selection sel.
func (v *Term) Copy(sel, text string) error { return tty.Put(sel, text) }

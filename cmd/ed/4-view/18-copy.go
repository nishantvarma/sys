func (v *term) Copy(sel, text string) error { return tty.Put(sel, text) }

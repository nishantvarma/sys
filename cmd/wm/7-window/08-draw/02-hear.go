// hear does a piece of the programs' news (handle).
func (v *window) hear(n news) {
	copied, done := v.s.handle(n)
	if copied != nil {
		v.w.Copy(copied.Sel, copied.Text)
	}
	v.done = v.done || done
}

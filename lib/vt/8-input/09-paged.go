// Paged moves the view as shift and a key ask, as in any terminal: a page
// back or on, which keeps a row of the last, to hist's first row, or to the
// live screen. It is false for any other key, and on the other screen,
// where these are the program's too.
func (t *Term) Paged(k Key, mods Mod) bool {
	n, ok := map[Key]int{
		PageUp:   t.rows - 1,
		PageDown: 1 - t.rows,
		Home:     len(t.hist),
		End:      -len(t.hist),
	}[k]
	if !ok || mods != Shift || t.mode&modealtscreen != 0 {
		return false
	}
	t.Scroll(n)
	return true
}

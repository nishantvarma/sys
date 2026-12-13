// yank is the act of y: the cursor row's address goes on the clipboard (Copy),
// as fm's y put a file's path there, where the row names a place, as a middle
// click's does (send). The cursor stays.
func (v *Term) yank(string) (to string, moved bool) {
	if c := v.cursor(v.rows()); c != nil && outline.Placed(c.ID) {
		v.Copy(filepath.Clean(c.ID))
	}
	return "", false
}

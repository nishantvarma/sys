// settle is what a screen does as its program ends. The cursor goes, and where
// it was on a last row that is blank, that row goes too, and the one that went
// off the top for it comes back (vt.Resize): so a group shows all said (fits).
func settle(t *vt.Term) {
	cols, rows := t.Size()
	_, y := t.Cursor()
	blank := textOf([]*strip{row(t.Line(y), false, 0, 0)}) == ""
	t.Write([]byte("\x1b[?25l\x1b[A"))
	if blank && y == rows-1 {
		t.Resize(cols, y)
		t.Resize(cols, rows)
	}
}

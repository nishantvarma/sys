// strip is a line as the window draws it: runs of text, one rune per column.
type strip struct {
	runs []run
	w    int
}

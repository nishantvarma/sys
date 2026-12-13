// term is ed's view on a terminal: it draws the outline on tty and reads
// keys from it, the mouse's among them. The window onto the text moves only
// to keep the cursor in sight (scroll).
type term struct {
	t        *tty.Term
	top, off int           // the first line and visual column shown
	last     *outline.Node // the lines drawn last, where a click lands
	mode     string        // the mode said last
	dragged  bool          // the left button is dragging
	press    time.Time     // the last press, at px, py, for a double tap
	px, py   int
}

// window is the desktop window, which draws a fr and takes its input.
type window struct {
	s    *fr
	w    win.Window
	text *typeface
	pic  *image.RGBA // what is drawn, of the window's size
	next time.Time   // when to draw though nothing comes (wake)
	done bool        // the frame has ended, and the window with it

	away     bool        // another window has the keys
	struck   time.Time   // the last key, or the eye's move (dark)
	hits     []hit       // where each pane was drawn, for a click
	bars     []barHit    // where each slot's bar was, for a click
	held     *pane       // where a button went down, for a drag
	from     image.Point // the cell it went down on
	clicks   tty.Clicks  // its presses, for a double click
	selects  string      // what it selects by, as in ed's view
	slides   bool        // it holds the mark at an edge (slide)
	at       image.Point // where the pointer was, for a crossing
	buttons  int         // those held then, but for the wheel's
	moved    time.Time   // the pointer's last event (wide)
	chord    bool        // ` was typed: the next key says what to do
	help     bool        // ` ? is showing the frame's keys over it
	eyed     *pane       // the pane with the eye at the last frame
	was      *pane       // the pane with the eye before, for ` ;
	selected *selected   // the word clicked, till a key or a press
}

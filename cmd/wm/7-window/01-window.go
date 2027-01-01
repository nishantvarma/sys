// window is the desktop window, which draws a desk and takes its input.
type window struct {
	s    *host
	w    win.Window
	text *typeface
	pic  *image.RGBA // what is drawn, of the window's size
	next time.Time   // when to draw though nothing comes (wake)
	done bool        // the desk has ended, and the window with it

	away     bool        // another window has the keys
	struck   time.Time   // the last key, or the eye's move (dark)
	held     *program    // where a button went down, for a drag
	from     image.Point // the cell of it that the pointer was on last
	clicks   tty.Clicks  // its presses, for a double click
	selects  string      // what it selects by, as in ed's view
	slides   bool        // it holds the mark at an edge (slide)
	hand     *hand       // or it holds the desk, and none of its programs
	at       image.Point // where the pointer was, for a crossing
	on       *program    // and what it was on, or nil
	buttons  int         // those held then, but for the wheel's
	moved    time.Time   // the pointer's last event (wide)
	chord    bool        // ` was typed: the next key says what to do
	sweeps   bool        // ` n was typed: the next drag sweeps
	eyed     *program    // the one with the eye at the last draw
	clicked  bool        // the hand has clicked since then
	selected *selected   // the word clicked, till a key or a press
	bottom   *program    // the bottom row, while it asks a line (asks)
	// slots are where the programs' slots are in the picture (paint), and
	// off is how far from its place the group in the hand is drawn, which
	// comes last (group)
	slots map[int]win.Slot
	off   image.Point
	// heard is the time of the last key or press, and passed that of the
	// last ` given to a tab's window, or -1 (letter)
	heard, passed time.Duration
}

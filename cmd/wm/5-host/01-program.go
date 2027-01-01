// The host holds a desk, and what runs for its names. fm, ed and ol run at the
// other end of a pipe, speaking -s, and any other in a terminal of the
// window's own (4-term).

// program is what runs for a name of the desk, or ran. For the line of a
// window that no line started it has no command and no terminal (bare).
type program struct {
	app
	run desk.Run
	is  string // what a window calls itself, in a tab that is but that
	cmd *exec.Cmd
	// term is the screen shown: a terminal's, or a view's console while
	// what it runs writes there (printed)
	term       *vt.Term
	cons       *vt.Term // a view's console, behind it
	pty        *os.File
	cols, high int
	// slot is the number of the place where another program can show a
	// window instead (win.Slot), 0 in a view, which has none; and filled
	// is whether one does: a film that a shell started, say
	slot   int
	filled bool
	// mark is the cells a drag marks: where it began, and is once it
	// moves, x a column and y a line as vt.Line counts it (span)
	mark       []image.Point
	first, off int  // a text's scroll: the first line and column shown
	gone       bool // it ended
	well       bool // and that was to end the desk (quits)
	due        bool // a click started it, and it has said nothing yet
	eyed       bool // it had the eye
	entered    bool // a return was typed on its terminal (seat)
	closes     bool // X asked a window of it to close (keep)
	rings      bool // it asks for you, till the eye is there (give)
	before     bool // it is the tab that its group showed before (recall)
	// changed are the rows its last draw changed, and since when
	changed map[string]bool
	since   time.Time
	did     *command // nil till a shell there says one
}

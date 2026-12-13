// pane is a tab of a frame's slot: a program, or a shell in a terminal.
type pane struct {
	app
	cmd *exec.Cmd
	// term is the screen shown: a shell's, or a program's console while
	// what it runs writes there (printed)
	term       *vt.Term
	cons       *vt.Term // a program's console, behind its view
	pty        *os.File
	name       string
	tab        string // the tab's name; the slot's for a slot of no tabs
	label      string // what a person says it is (relabel)
	before     *pane  // the tab in its slot's place before it (put)
	cols, high int
	// mark is a terminal's cells a drag marks: where it began, then
	// where it is once it moves, x a column and y a line as vt.Line
	// counts it (span)
	mark       []image.Point
	first, off int  // a text's scroll: the first line and column shown
	gone       bool // what ran in it ended
	talks      bool // started by t % to be talked to (hand)
	// changed are the rows its last draw changed, and since when
	changed map[string]bool
	since   time.Time
}

// pane is a tab of a frame's slot: a program, or a shell in a terminal.
type pane struct {
	app
	cmd *exec.Cmd
	// term is the screen shown: a shell's, or a program's console while
	// what it runs writes there (handle)
	term       *vt.Term
	cons       *vt.Term // a program's console, behind its view
	pty        *os.File
	name       string
	tab        string // the tab's name; the slot's for a slot of no tabs
	before     *pane  // the tab in its slot's place before it (put)
	cols, high int
	// mark is a terminal's cells a drag marks: where it began, then
	// where it is once it moves, x a column and y a line as vt.Line
	// counts it (span)
	mark       []image.Point
	first, off int  // a text's scroll: the first line and column shown
	gone       bool // what ran in it ended
	talks      bool // started by t % to be talked to (hand)
	told       bool // it printed, out of sight (tabBar)
	idle       bool // a shell no one has used, whose prompt is no news
	// changed are the rows its last draw changed, and since when
	changed map[string]bool
	since   time.Time
	way     int // the wheel's last turn, 1 down or -1 up, at turned
	turned  time.Duration
}

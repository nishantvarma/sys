type pane struct {
	app // the program as the window holds it
	cmd *exec.Cmd
	// the screen the pane shows: a shell's (4-term), or a program's
	// console while what the program runs writes there (handle)
	term       *vt.Term
	cons       *vt.Term // a program's console, behind its view (launch)
	pty        *os.File
	name       string
	tab        string // the tab it shows, by name; its slot's, for none
	before     *pane  // the tab in its slot's place before it (put)
	cols, high int
	first, off int  // a text's scroll: the first line and column shown
	gone       bool // what ran in it ended
	way        int  // the wheel's last turn, 1 down, -1 up, at turned
	turned     time.Duration
}

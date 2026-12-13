// fr is the frame the window hosts: its slots, their tabs and the eye.
type fr struct {
	frame []slot
	// panes is the tab in each slot's place, by slot name: of the tabs a
	// slot shows together, the one the eye was on last (put). order is
	// the panes the frame shows, in reading order (shown).
	panes map[string]*pane
	tabs  map[string][]*pane
	order []*pane
	// panel is the panel's slot name; hidden is the window's alone to
	// keep; down stacks the tabs the panel shows together, as ` " asks,
	// instead of side by side
	panel  string
	hidden bool
	down   bool
	eye    int   // order's index of the pane keys go to
	was    *pane // the last pane outside the panel the eye was on
	named  int   // the last terminal's number; the panel's own is 1
	zoomed bool  // the eye's slot alone over the frame
	face   *pane // fm's pane, whose end ends the frame
	// unsaved is the file where ed names its unsaved work; lock is held
	// for the window's life (own)
	unsaved string
	unseen  string // the tabs out of sight, as last said (unsee)
	lock    *os.File
	events  chan news
	rang    bool // a terminal rang its bell (urgent)
	// dir and env are the frame's folder and its programs' environment,
	// outside tmux; a press says cur in them (lookat, say)
	dir string
	env []string
}

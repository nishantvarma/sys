type studio struct {
	frame []slot
	// by slot name, the tab in each one's place, of those it shows
	// together the one the eye was on last (put); its tabs, in their
	// order; and the panes the frame shows, as it reads (shown)
	panes map[string]*pane
	tabs  map[string][]*pane
	order []*pane
	// the frame's panel, by its slot's name, and whether it is hidden,
	// which the window alone keeps; whether those it shows together
	// stand one above another, as ` " asks, or side by side
	panel  string
	hidden bool
	down   bool
	eye    int   // order's index of the one keys go to
	named  int   // the last name given a terminal, 1 the panel's own
	zoomed bool  // its slot shown alone, over the frame, as tmux zooms
	face   *pane // fm's, whose end ends the frame
	// the window's unsaved file, where ed names work it holds unsaved,
	// and the lock it holds for its life (own)
	unsaved string
	lock    *os.File
	events  chan news
	// the frame's folder, and its programs' world, outside tmux: what a
	// look says cur in, as they hear it (look)
	dir string
	env []string
}

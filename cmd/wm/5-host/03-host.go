// host is a desk as the window shows it, and what runs for its names. All but
// the eye, and which group lies on which, is the text as read last (follow).
type host struct {
	desk   *desk.Desk
	screen *desk.Spot
	w, h   int   // the room, in letters
	wrong  error // what is wrong with the text there now
	// manages is whether the windows of others are here too, others are
	// those, and close asks one to close, by its number (14-others)
	manages bool
	others  []*other // the one that was used last is the last
	close   func(slot int)
	// held is the desk while its text cannot be read or written, for stuck
	// says why, and over the text that stood there then (load)
	held  *desk.Desk
	stuck error
	over  string
	// endings are what is to close, and notice is what the bottom row says
	// of one that did not, till a key or a press (closes)
	endings []*ending
	notice  string
	whole   bool // the tab with the eye has the whole screen (asked)
	// left are the programs whose windows went as the desk ends, the last
	// since then (ended)
	left  []int
	since time.Time
	// hand is what a drag does to the desk, seen and not yet written
	// (`cmd/wm/7-window/14-hand/01-hand.go`)
	hand act
	// programs are those that had the eye, the last first, then the rest
	programs []*program
	eye      *program // the one that keys go to
	lent     *program // the one that had them, as it was put away
	raised   []string // the groups, the last on top (order)
	unseen   string   // those out of sight, as last said (unsee)
	lock     *os.File // held for the window's life (own)
	events   chan news
	replies  []func() // to those who wait for the next picture (answer)
	rang     bool     // a terminal rang its bell (printed)
	// newSlot makes one for a program that starts at a place (win.Window)
	newSlot func(desk.Place) int
	// dir and env are the desk's folder and its programs' environment,
	// outside tmux; a press says cur in them (lookat, plumb)
	dir string
	env []string
}

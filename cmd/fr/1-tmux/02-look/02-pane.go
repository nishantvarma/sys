// pane is one of tmux's. On one that a desk started tmux keeps what it was
// shown as last: its name by its path, @name, and @before, the tab that it
// took the place of in its group. One that you split off has none.
type pane struct {
	id, pid         string
	name, before    string
	program, dir    string
	run             desk.Run // by the text now, or none
	in              string   // the group on the desk that it is in
	seen, eye, last bool     // last had the eye before
	dead            bool     // its program ended
	mute, fills     bool     // it said nothing, or fills the screen
	// one that starts as the desk is poured is told under as its $card. A
	// press has it due, and it shows once it says something
	starts, due bool
	under       string
}

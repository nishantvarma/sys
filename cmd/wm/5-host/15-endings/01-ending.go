// What is to close, by X, × or q, has its windows asked, where it has any, for
// only their programs know what they hold unsaved. Nothing is ended by force.

// ending is a tab, a group, or for no run the desk, that is to close. Who said
// so waits for that two seconds.
type ending struct {
	run desk.Run
	// in are the windows that were there as it was said, and no other is
	// asked: one that comes later may be a program's question, whether to
	// save
	in    []*other
	asked map[*other]bool
	why   error // none is asked, for one there cannot be
	by    time.Time
	to    net.Conn // who waits, or nil, and then the bottom row tells
}

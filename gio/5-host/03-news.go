// news is one thing for the window's thread: a pane's message, what its
// shell wrote, or its end; or, with no pane, a change to cur, or what
// studio asked of the window, and the connection to answer it on
// (answer)
type news struct {
	p     *pane
	m     *in
	out   []byte
	ended bool
	ask   *state.Asked
	to    net.Conn
}

// news is one event for the window's thread. With a pane, it is a message,
// what came on its pty, or its end; with none, a change to cur, a word that c
// has said (take), or an ask from fr with the connection to answer it on
// (answer).
type news struct {
	p     *pane
	m     *in
	out   []byte
	ended bool
	paste string
	took  *taken
	ask   *state.Asked
	to    net.Conn
}

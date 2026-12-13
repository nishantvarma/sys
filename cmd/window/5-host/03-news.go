// news is one event for the window's thread. With a pane, it is a message,
// what came on its pty, or its end; with none, a word that c has said
// (selectWord), or an ask from fr with the connection to answer it on
// (answer).
type news struct {
	p        *pane
	m        *outline.Msg
	out      []byte
	ended    bool
	selected *selected
	ask      *state.Asked
	to       net.Conn
}

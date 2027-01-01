// news is one event for the window's thread. With a program, it is a message,
// what came on its pty, or its end; with none, a word that c has said
// (selectWord), an ask from fr with the connection to answer it on (answer),
// or with nothing at all that a desk's text may be another (follow).
type news struct {
	p        *program
	m        *tree.Msg
	out      []byte
	ended    bool
	selected *selected
	ask      *state.Asked
	to       net.Conn
}

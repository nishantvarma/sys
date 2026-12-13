// New is a terminal cols by rows, at least a cell, with what the program
// reads going to in: st's tnew. in must take what it is given without
// waiting on the program, which may be busy writing what the host has yet
// to read: st's ttywrite reads while it waits, and a host queues.
func New(cols, rows int, in io.Writer) *Term {
	t := &Term{in: in, c: cursor{attr: Cell{Fg: Fore, Bg: Back}}}
	t.Resize(max(1, cols), max(1, rows))
	t.reset()
	return t
}

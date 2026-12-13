// Term is the terminal a program runs on, in raw mode from New to Close.
type Term struct {
	fd    int
	state *term.State
	out   *bufio.Writer
	queue []Key
	rest  []byte
	winch *os.File // read end of the self-pipe SIGWINCH is forwarded onto
	wake  *os.File // its write end, for Wake
	focus bool     // focus reporting asked for, so Suspend lends it out
	mouse bool     // mouse reporting asked for, lent out the same way
	paste bool     // fenced pastes asked for, lent out the same way
	frame []string // the rows Frame wrote last; nil when none are known
	backH bool     // backspace sends ^H (erases), so ^? is ctrl's
}

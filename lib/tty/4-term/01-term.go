// Term is the terminal a program runs on, in raw mode from Open to Close.
type Term struct {
	fd    int
	state *term.State
	out   *bufio.Writer
	queue []Key
	rest  []byte
	winch *os.File // read end of the self-pipe SIGWINCH is forwarded onto
	wake  *os.File // its write end, for Wake
	modes []Mode   // what the program asked for, lent out by Suspend
	frame []string // the rows Frame wrote last; nil when none are known
	backH bool     // backspace sends ^H (erases), so ^? is ctrl's
}

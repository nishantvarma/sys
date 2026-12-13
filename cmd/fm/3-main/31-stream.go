// stream is fm with its view at the other end of its stdin and stdout, a
// JSON line each way (outline.Stream), for a host that draws fm where it
// likes, as gio's frame does and studio will once it hosts the slots
// (`doc/todo/04-studio/02-slots`); nothing else of fm's goes to stdout. A host
// may give fm a console, as its stderr and controlling terminal: what fm
// runs runs there, and a Ctrl-C there is the child's. fm starts without
// the eye, saying nothing to cur, until the host's focus key gives it.
func (m *fm) stream() error {
	if err := os.Chdir(m.cwd); err != nil {
		return err
	}
	m.ui = outline.Stream(os.Stdin, os.Stdout)
	m.on = false
	if term.IsTerminal(int(os.Stderr.Fd())) {
		f, err := os.OpenFile("/dev/tty", os.O_RDWR, 0)
		if err == nil {
			m.cons = f
			catchInterrupt()
		}
	}
	m.ls()
	m.land(m.pos[m.cwd])
	m.loop()
	return nil
}

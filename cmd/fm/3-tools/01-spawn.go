// spawn runs a command on fm's terminal, its view suspended, or on its
// console, and waits. A failure pauses, to be read, and wait pauses whatever
// comes. It returns whether the command ran and ended well.
func (m *fm) spawn(wait bool, args ...string) bool {
	c := exec.Command(args[0], args[1:]...)
	c.Dir = m.cwd
	c.Stdin, c.Stdout, c.Stderr = os.Stdin, os.Stdout, os.Stderr
	if m.t != nil {
		m.t.Suspend()
		defer m.t.Resume()
	} else {
		c.Stdin, c.Stdout, c.Stderr = m.cons, m.cons, m.cons
	}
	tookInterrupt() // stale Ctrl-C; the child owns the next one
	err := c.Run()
	if tookInterrupt() {
		return false // Ctrl-C: back to the pane, with nothing to read
	}
	if _, ended := err.(*exec.ExitError); err != nil && !ended {
		fmt.Fprintln(c.Stderr, "fm:", err) // it never started
	}
	if wait || err != nil {
		p := exec.Command("pause")
		p.Stdin, p.Stdout, p.Stderr = c.Stdin, c.Stdout, c.Stderr
		p.Run()
	}
	return err == nil
}

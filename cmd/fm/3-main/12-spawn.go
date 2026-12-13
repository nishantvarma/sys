// spawn runs a command on fm's terminal, its view suspended, or on its
// console, and waits. In a window, with neither, only o, e and r run, without
// input or output, for they open what they are given beside fm
// (`sh/spawn`); the rest say they need the terminal. cur adds the row
// under the cursor as the last argument, and wait pauses after the
// command, as a failure does.
func (m *fm) spawn(cur, wait bool, args ...string) {
	if cur {
		args = append(args, m.cur())
	}
	var cmd []string
	for _, a := range args {
		if a != "" {
			cmd = append(cmd, a)
		}
	}
	if len(cmd) == 0 {
		return
	}
	if m.t == nil && m.cons == nil {
		if cmd[0] != cmdOpen && cmd[0] != cmdEdit &&
			cmd[0] != cmdRead {
			m.flash(cmd[0] + ": needs the terminal")
			return
		}
		c := exec.Command(cmd[0], cmd[1:]...)
		c.Dir = m.cwd
		if err := c.Start(); err != nil {
			m.flash(cmd[0] + ": " + err.Error())
			return
		}
		go c.Wait() // reap it, as detach does
		return
	}
	c := exec.Command(cmd[0], cmd[1:]...)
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
		return // Ctrl-C: back to the pane, with nothing to read
	}
	// ran: exited non-zero; bad: never started (not found, not
	// executable)
	_, ran := err.(*exec.ExitError)
	bad := err != nil && !ran
	if bad {
		fmt.Fprintln(c.Stderr, "fm:", err)
	}
	if wait || ran || bad {
		p := exec.Command("pause")
		p.Stdin, p.Stdout, p.Stderr = c.Stdin, c.Stdout, c.Stderr
		p.Run()
	}
}

// terminal starts c on a pty of pane p's (vt.Start) and is its screen, st's.
// What c writes comes to the window's thread as news, which puts it on the
// screen (handle), until the pty closes; then gone closes. What the screen
// sends c goes through a typist, so the window never waits on a program slow
// to read. It serves a shell's terminal, the whole of its pane (openterm), or
// a program's console, behind its view (launch).
func (s *studio) terminal(p *pane, c *exec.Cmd) (t *vt.Term,
	gone <-chan struct{}, err error) {
	f, err := vt.Start(c, 80, 24)
	if err != nil {
		return nil, nil, err
	}
	ty := &typist{wake: make(chan struct{}, 1), gone: make(chan struct{})}
	p.pty = f
	go ty.run(f)
	go func() {
		for b := make([]byte, 32<<10); ; {
			n, err := f.Read(b)
			if n > 0 {
				out := slices.Clone(b[:n])
				s.events <- news{p: p, out: out}
			}
			if err != nil {
				break
			}
		}
		close(ty.gone)
	}()
	return vt.New(80, 24, ty), ty.gone, nil
}

// terminal starts c on a pty of p's (vt.Start) and is its screen, st's. What c
// writes comes to the window's thread as news, which puts it on the screen
// (printed), until the pty closes; then gone closes. What the screen sends c
// goes through a typist, so the window never waits on a program slow to read.
func (s *host) terminal(p *program, c *exec.Cmd, cols, rows int) (t *vt.Term,
	gone <-chan struct{}, err error) {
	f, err := vt.Start(c, cols, rows)
	if err != nil {
		return nil, nil, err
	}
	ty := &typist{p: p, wake: make(chan struct{}, 1),
		gone: make(chan struct{})}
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
	return vt.New(cols, rows, ty), ty.gone, nil
}

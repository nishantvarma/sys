// serve listens on the window's socket (state.Socket) for what studio
// asks, a connection an ask, a line of JSON (state.Asked), and hands
// each to the window's thread with the connection it is answered on
// (answer). The socket is the user's alone, for an ask types into a
// shell; an asker has a second to say its line, of a megabyte at the
// most. The window owns none's state (own), so the socket is its own to
// make
func (s *studio) serve() error {
	at := state.Socket()
	l, err := net.Listen("unix", at)
	if err != nil {
		return err
	}
	if err := os.Chmod(at, 0o600); err != nil {
		return err
	}
	go func() {
		for {
			c, err := l.Accept()
			if errors.Is(err, net.ErrClosed) {
				return
			}
			if err != nil { // out of descriptors, say: it passes
				fmt.Fprintln(os.Stderr, "window: socket:", err)
				time.Sleep(time.Second)
				continue
			}
			go func() {
				a := &state.Asked{}
				c.SetReadDeadline(time.Now().Add(time.Second))
				if json.NewDecoder(io.LimitReader(c,
					1<<20)).Decode(a) != nil {
					c.Close()
					return
				}
				s.events <- news{ask: a, to: c}
			}()
		}
	}()
	return nil
}

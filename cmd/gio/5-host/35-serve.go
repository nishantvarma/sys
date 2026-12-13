// serve listens on the window's socket (state.Socket) for what studio asks,
// one ask per connection, a line of JSON (state.Asked), and hands each to the
// window's thread with the connection to answer it on (answer). The socket is
// the user's alone, for an ask can type into a shell. An asker has a second to
// send its line, a megabyte at most.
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
			if err != nil { // out of descriptors, say; that passes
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

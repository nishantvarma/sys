// Stream is a view at the other end of a byte stream, a pipe or a socket,
// which carries one JSON message a line.
func Stream(r io.Reader, w io.Writer) View {
	in := make(chan Msg)
	go func() {
		defer close(in)
		Hear(r, func(m Msg) { in <- m })
	}()
	return &stream{in: in, out: json.NewEncoder(w),
		wake: make(chan struct{}, 1), w: 80, h: 24}
}

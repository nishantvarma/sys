// Stream is a view at the other end of a byte stream, a pipe or a socket,
// which carries one JSON message a line.
func Stream(r io.Reader, w io.Writer) View {
	return &stream{json.NewDecoder(r), json.NewEncoder(w), 80, 24, nil}
}

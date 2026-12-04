// newApp is a program as the window holds it, writing to out; sys/view,
// which lays out what is no text, says how each kind looks, as on the
// terminal.
func newApp(out *json.Encoder) app {
	home, _ := os.UserHomeDir()
	return app{out: out, v: view.New(nil, home)}
}

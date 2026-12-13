func newApp(out *json.Encoder) app {
	home, _ := os.UserHomeDir()
	return app{out: out, v: view.New(nil, home)}
}

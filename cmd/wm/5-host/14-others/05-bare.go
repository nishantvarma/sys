// bare is the tab of a window that no line started, which runs nothing. It is
// called as the window calls itself.
func bare(r desk.Run, name string) *program {
	return &program{app: newApp(json.NewEncoder(io.Discard)), run: r,
		is: name}
}

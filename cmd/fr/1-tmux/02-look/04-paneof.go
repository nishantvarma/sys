// paneOf is a pane by its facts, and seen if it stands in window id.
func paneOf(line, id string) *pane {
	f := strings.SplitN(line, TAB, 12)
	seen := f[11] == id
	return &pane{id: f[0], pid: f[1], name: f[2], before: f[3],
		program: f[4], dir: f[5], seen: seen, eye: seen && f[6] == "1",
		last: f[7] == "1", dead: f[8] == "1", mute: f[9] == "00",
		fills: f[10] == "1"}
}

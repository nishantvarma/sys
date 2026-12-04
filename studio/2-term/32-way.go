// way is how a tab joins those its slot shows, tmux's flag: under, for
// the panel's while the frame's window keeps @studio-down, as l stack
// left it (turn), else beside.
func (t *tmux) way(win, slot string) string {
	panel, _ := t.run("show", "-wqv", "-t", win, "@studio-panel")
	down, _ := t.run("show", "-wqv", "-t", win, "@studio-down")
	if slot == panel && down != "" {
		return "-v"
	}
	return "-h"
}

// way is the join-pane flag: -v for the panel while @studio-down is set,
// as l stack leaves it, else -h.
func (t *tmux) way(win, slot string) string {
	panel, _ := t.run("show", "-wqv", "-t", win, "@studio-panel")
	down, _ := t.run("show", "-wqv", "-t", win, "@studio-down")
	if slot == panel && down != "" {
		return "-v"
	}
	return "-h"
}

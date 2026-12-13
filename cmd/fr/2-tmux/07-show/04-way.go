// way is the join-pane flag: -v for the panel while @fr-down is set,
// as fr tab stack leaves it, else -h.
func (t *tmux) way(win, slot string) string {
	panel, _ := t.run("show", "-wqv", "-t", win, "@fr-panel")
	down, _ := t.run("show", "-wqv", "-t", win, "@fr-down")
	if slot == panel && down != "" {
		return "-v"
	}
	return "-h"
}

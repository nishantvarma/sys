// way is how join-pane stands a slot's panes: -v for the panel while @fr-down
// is set, as fr tab stack leaves it (split), else -h.
func (w window) way(slot string) string {
	if slot == w.panel() && w.option("@fr-down") != "" {
		return "-v"
	}
	return "-h"
}

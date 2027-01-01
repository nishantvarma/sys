// note keeps the text that is shown, and which panes are out of sight, each by
// the process it started with, so that they hear nothing till they are shown
// (`lib/watch/1-watcher/05-unseen.go`). The one that went last is the first.
func (h *host) note(in []*pane) error {
	var out []string
	for _, p := range h.eyed() {
		if p.in != "" && !slices.Contains(in, p) {
			out = append(out, p.pid)
		}
	}
	err := state.Put(state.Path("shown", h.id), []byte(h.desk.String()))
	return cmp.Or(err, state.Write(state.Path("unseen", h.id),
		strings.Join(out, " ")))
}

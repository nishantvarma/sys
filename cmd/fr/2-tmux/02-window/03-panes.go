// panes is what a format says of each pane of the frame that a filter keeps, 1
// for all, a line each, in the window or out of sight.
func (w window) panes(filter, format string) (string, error) {
	return tmux("list-panes", "-a", "-f",
		"#{&&:#{==:#{@frame},"+w.id+"},"+filter+"}", "-F", format)
}

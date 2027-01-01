// home is your own session that shows a desk's window, as a target, or "", for
// tmux alone would take the desk's as well.
func home(id string) string {
	out, _ := tmux("list-windows", "-a", "-F", "#{session_id}:", "-f",
		"#{&&:#{==:#{window_id},"+id+"},#{!=:#{session_name},"+
			strings.Trim(back(id), "=:")+"}}")
	first, _, _ := strings.Cut(out, NL)
	return first
}

// desk is the window of the desk that a word is for, the pane's (deskOf). From
// a pane that is on none, names, read and type reach the last that was opened;
// but any other word has none, for this is another there, and o would show the
// this of that desk. With no $TMUX tmux would find a desk that you are not in.
func (a asked) desk() (id string) {
	if os.Getenv("TMUX") == "" {
		return ""
	}
	if id = deskOf(a.pane); id == "" && slices.Contains(
		[]string{"names", "read", "type"}, a.word) {
		id, _ = tmux("show", "-gqv", "@fr")
	}
	return id
}

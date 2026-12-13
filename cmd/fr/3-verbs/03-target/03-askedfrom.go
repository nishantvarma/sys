// askedFrom is the pane a verb is asked from, and its words: the pane that -t
// names, as a key or a press in tmux does (named), else the one it runs in.
func askedFrom(args []string) (pane string, words []string, named bool) {
	if len(args) > 1 && args[0] == "-t" {
		return args[1], args[2:], true
	}
	return os.Getenv("TMUX_PANE"), args, false
}

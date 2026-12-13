// tmux runs tmux commands. A dry one prints them and answers with made-up
// ids counted in n; made says the back session exists, for a dry run.
type tmux struct {
	dry  bool
	n    int
	made bool
}

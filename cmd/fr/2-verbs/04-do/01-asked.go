// asked is a word of fr as it is said in tmux: what stands after it; the pane
// it is said from, or that -t names, as a key and a press do; and the folder.
type asked struct {
	word  string
	args  []string
	pane  string
	named bool
	dir   string
}

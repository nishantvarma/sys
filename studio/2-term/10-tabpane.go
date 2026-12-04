// tabPane is a tab as tmux holds it: its pane, the window the pane is in,
// the frame's when it is a tab shown, its name, whether what ran in it
// has ended, whether its window's eye is on it, and the pane in its
// slot's place before it, @before (show).
type tabPane struct {
	pane, window, name string
	dead, eye          bool
	before             string
}

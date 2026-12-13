// tabPane is a tab as tmux holds it. window is the frame's while the tab is
// shown; before is the pane it replaced in its slot's place, @before.
type tabPane struct {
	pane, window, name string
	dead, eye          bool
	before             string
}

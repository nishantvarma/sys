// tabPane is a tab as tmux holds it, in its pane, and its slot. before is the
// pane it replaced in its slot's place, @before.
type tabPane struct {
	tabs.Tab
	slot, pane, before string
	dead               bool
}

// slot is a pane, or a split into slots. share is its percent of its
// parent. cmd is empty for a shell; at is the frame's path:line for it.
type slot struct {
	name  string
	share int
	cmd   string
	at    string
	kids  []*slot
	tabs  []*tab
}

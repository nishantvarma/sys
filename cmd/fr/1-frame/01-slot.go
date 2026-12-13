// slot is a pane, or a split into two slots. share is its percent of its
// parent. cmd is empty for a shell.
type slot struct {
	name  string
	share int
	cmd   string
	kids  []*slot
	tabs  []*tab
}

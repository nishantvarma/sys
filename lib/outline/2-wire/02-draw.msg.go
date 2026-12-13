// draw is a tree with the program's status and state. When only the cursor
// moved since the last tree, it holds no tree, and Cur says where the
// cursor is, as Cursor gives it.
type draw struct {
	Tree   *Node    `json:"tree,omitempty"`
	Status string   `json:"status"`
	State  []string `json:"state,omitempty"`
	Cur    []int    `json:"cur,omitempty"`
}

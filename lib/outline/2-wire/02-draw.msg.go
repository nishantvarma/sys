// draw is a tree with the program's status and state. When only the cursor
// moved since the last tree, it holds no tree, and Cur says where the
// cursor is, as Cursor gives it. A text drawn again holds only the lines that
// changed, and Head and Tail say how many stand round them, as Stand does.
type draw struct {
	Tree   *Node    `json:"tree,omitempty"`
	Head   int      `json:"head,omitempty"`
	Tail   int      `json:"tail,omitempty"`
	Status string   `json:"status"`
	State  []string `json:"state,omitempty"`
	Cur    []int    `json:"cur,omitempty"`
}

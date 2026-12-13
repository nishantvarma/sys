// in is a message from a program: a tree to draw, a prompt, or text to copy.
type in struct {
	Draw *struct {
		Tree   *outline.Node // nil for the tree drawn last
		Status string
		State  []string
		Cur    []int // where its cursor is now (outline.Cursor)
	}
	Ask  *struct{ Prompt, Def string }
	Copy *struct{ Text string }
}

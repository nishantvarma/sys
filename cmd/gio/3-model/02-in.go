// in is a message from a program: a tree to draw, a prompt, or text to copy.
type in struct {
	Draw *struct {
		Tree       *outline.Node // nil for the tree drawn last
		Head, Tail int           // lines that stand (outline.Stand)
		Status     string
		State      []string
		Cur        []int // where its cursor is now (outline.Cursor)
	}
	Ask *struct {
		Prompt, Def string
		Key         bool // the next key answers, not a line
	}
	Copy *struct{ Text string }
}

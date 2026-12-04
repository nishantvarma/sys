type in struct {
	Draw *struct {
		Tree   *outline.Node // none: the tree drawn last
		Status string
		State  []string
		Cur    []int // where its cursor is now, as outline.Cursor says
	}
	Ask  *struct{ Prompt, Def string }
	Copy *struct{ Text string }
}

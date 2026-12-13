// hands makes the pointer a hand over each chip in row, for each is a button.
func hands(gtx layout.Context, row image.Rectangle, chips []view.Chip,
	cw int) {
	for _, c := range chips {
		area := clip.Rect(across(row, c, cw)).Push(gtx.Ops)
		pointer.CursorPointer.Add(gtx.Ops)
		area.Pop()
	}
}

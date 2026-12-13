// across is the part of row that chip c takes, its columns cw wide.
func across(row image.Rectangle, c view.Chip, cw int) image.Rectangle {
	return image.Rect(row.Min.X+c.From*cw, row.Min.Y,
		row.Min.X+c.To*cw, row.Max.Y)
}

// across is the part of row that chip c takes.
func (v *window) across(row image.Rectangle, c view.Chip) image.Rectangle {
	return image.Rect(row.Min.X+c.From*v.text.cell, row.Min.Y,
		row.Min.X+c.To*v.text.cell, row.Max.Y)
}

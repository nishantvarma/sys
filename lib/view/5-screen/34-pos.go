// pos is where the cursor is among what the view shows, 12/34; empty for a
// picture, which scrolls, or when there are no rows.
func (v *Term) pos() string {
	rows := v.rows()
	if v.isPicture() || len(rows) == 0 {
		return ""
	}
	return fmt.Sprintf("%d/%d", v.curRow(rows)+1, len(rows))
}

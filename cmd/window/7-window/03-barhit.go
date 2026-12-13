// barHit is a slot's bar as it was drawn last: its line, the slot, and where
// each button stands on it, for a press there (onBar).
type barHit struct {
	area  image.Rectangle
	slot  string
	chips []view.Chip
}

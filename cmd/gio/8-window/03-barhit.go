// barHit is a slot's bar as it was drawn last: its line, the slot, and where
// each tab's name stands on it, for a press there to show that tab.
type barHit struct {
	area  image.Rectangle
	slot  string
	chips []view.Chip
}

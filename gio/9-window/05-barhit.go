// barHit is a slot's bar as it was drawn last: its line, the slot, and
// where each tab's name stands on it, the tab a press there shows
type barHit struct {
	area  image.Rectangle
	slot  string
	chips []view.Chip
}

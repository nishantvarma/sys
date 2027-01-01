// Slot is a place in the window where another program can show a window of its
// own, once it is told the slot's number: At in the picture, or out of sight
// where that is empty, and hidden there by what lies Over it.
type Slot struct {
	At   image.Rectangle
	Over []image.Rectangle
}

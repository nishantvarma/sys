// Clicks tells a double click and a triple one from a first: it keeps the last
// left press, its cell and its time, and which it was.
type Clicks struct {
	x, y int
	at   time.Time
	n    int // the presses of this click so far, 0 before a first
}

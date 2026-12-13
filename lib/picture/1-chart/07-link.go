// link is an arrow's piece from a rank to the next. leave and arrive are where
// it stands on each of its boxes, and turn is the row it turns in, where the
// two are not in line.
type link struct {
	up, low         *box
	upHead, lowHead bool
	leave, arrive   int
	turn            int
}

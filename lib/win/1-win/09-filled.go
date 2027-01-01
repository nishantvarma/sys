// Filled is news of a slot: whether another program shows a window there now.
// By is set for one that came by itself, in a slot of its own (Manage), whose
// number is X's for the window.
type Filled struct {
	Slot int
	Now  bool
	By   *Other
}

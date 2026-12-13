// binding is an act of a lens's own, as fm's are: its key, its verb, as a
// message says it (outline.Key), what it does, as ? says it, none where ?
// leaves it out, and its act, on the row the cursor is on. What the act
// returns the status line shows once: why it did not, mostly.
type binding struct {
	key  string
	verb string
	desc string
	act  func(l *lensing, ev outline.Key) string
}

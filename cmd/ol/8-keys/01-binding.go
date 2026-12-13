// binding is a key a lens does itself, as ed's and fm's are: the key, what it
// does, as ? says it, none where ? leaves it out, and its act, on the row the
// cursor is on. What the act returns the status line shows once: why it did
// not, mostly.
type binding struct {
	key  string
	desc string
	act  func(l *lensing, ev outline.Key) string
}

// binding is an act of fm's: its key, its verb, as a message says it
// (outline.Key), and what it does, as ? says it, none where ? leaves it out.
type binding struct {
	key  string
	verb string
	desc string
	act  func(*fm)
}

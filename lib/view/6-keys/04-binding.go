// binding is one of the view's own keys: the key, its help, the prompt it asks
// a line by, if any (Asks), and its act. The key is named here alone; an act
// is told what to do by its row.
type binding struct {
	key  string
	desc string
	ask  string
	act  act
}

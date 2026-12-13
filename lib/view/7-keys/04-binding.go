// binding is one of the view's own keys: the key, its help, the prompt it asks
// a line by, if any (Asks), and its act on the tree drawn last, given that
// line: the row the cursor goes to, moved false where it stays. The key is
// named here alone; an act is told what to do by its row.
type binding struct {
	key  string
	desc string
	ask  string
	act  func(v *Term, line string) (to string, moved bool)
}

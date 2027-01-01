// binding is one of the window's keys, as fm's are: the key, what it does, as
// ` ? says it, and its act, nil for one that has another.
type binding struct {
	key  string
	desc string
	act  func(*window)
}

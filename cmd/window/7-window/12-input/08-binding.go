// binding is one of the frame's keys, as fm's are: the key, what it does, as
// ` ? says it, and its act, nil for one that stroke or chorded does itself.
type binding struct {
	key  string
	desc string
	act  func(*window)
}

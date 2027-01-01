// pickRow is the letter a verb's row shows: it goes to that row and picks it,
// where the thing has the verb, for a url has no X.
func pickRow(key string) func(l *lensing, ev tree.Key) string {
	return func(l *lensing, ev tree.Key) string {
		id := "info#" + key
		if trail(l.made.tree.Kids, id) == nil {
			return "it has no " + key
		}
		l.row = id
		return pick(l, ev)
	}
}

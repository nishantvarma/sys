// saying is an act of ed's as a message says it (outline.Key): its verb, the
// key that does the like, and the act. Its keys stay a way to type, 3w and
// x d, so the two are apart.
type saying struct {
	verb string
	key  string
	act  func(*editor)
}

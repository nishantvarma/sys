// saying is an act of ed's as a message says it (outline.Key): its verb, the
// key that does the like, whether it takes a noun, the lines it is of, and the
// act. Its keys stay a way to type, 3w and x d, so the two are apart.
type saying struct {
	verb, key string
	noun      bool
	act       func(*editor)
}

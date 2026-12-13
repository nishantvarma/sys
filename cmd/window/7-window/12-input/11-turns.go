// turns is the act that turns the tabs of the slot with the eye by word
// (turned).
func turns(word string) func(*window) {
	return func(v *window) {
		v.turned(v.s.order[v.s.eye].name, word)
	}
}

// say is a key, or a click, that is a word of fr's, said from the tab with the
// eye.
func say(word string, args ...string) func(*window) {
	return func(v *window) {
		v.s.does(&state.Asked{Word: word, Args: args,
			From: v.s.eye.run.Path()})
	}
}

// bound is the act ev asks for, by its verb, or else by its key.
func bound(ev outline.Key) (binding, bool) {
	for _, b := range bindings() {
		if ev.Verb == "" && b.key == ev.Name ||
			ev.Verb != "" && b.verb == ev.Verb {
			return b, true
		}
	}
	return binding{}, false
}

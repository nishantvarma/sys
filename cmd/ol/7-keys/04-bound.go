// bound is the lens's act that ev asks for, by its verb, or else by its key,
// or nil.
func (l *lensing) bound(ev outline.Key) *binding {
	for _, b := range l.bindings() {
		if ev.Verb == "" && b.key == ev.Name ||
			ev.Verb != "" && b.verb == ev.Verb {
			return &b
		}
	}
	return nil
}

// bound is the act ev asks for, by its verb, or else by its key, or nil.
func (m *fm) bound(ev outline.Key) *binding {
	if ev.Verb == "" {
		return m.keys[ev.Name]
	}
	for _, b := range m.order {
		if b.verb == ev.Verb {
			return b
		}
	}
	return nil
}

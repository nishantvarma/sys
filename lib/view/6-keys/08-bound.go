func (v *Term) bound(name string) (binding, bool) {
	kind := ""
	if v.last != nil {
		kind = v.last.Kind
	}
	for _, b := range bindings(kind) {
		if b.key == name || vi[b.key] == name {
			return b, true
		}
	}
	return binding{}, false
}

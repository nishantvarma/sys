// bindings are the lens's keys, then the shared ones it does not bind itself:
// the first to match runs, so a shared key the lens rebinds would be listed
// by ? and never fire.
func (l *lensing) bindings() []binding {
	own := lenses[l.lens].keys
	out := slices.Clone(own)
	for _, b := range lensKeys() {
		if !slices.ContainsFunc(own, func(o binding) bool {
			return o.key == b.key
		}) {
			out = append(out, b)
		}
	}
	return out
}

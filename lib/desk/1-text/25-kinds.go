// kinds are those of a group, in the order they are written: the shared names
// that fit its text, a sentence, or of an address the path. One that has names
// and no text is of the kinds of each. The desk is of the one called so, but a
// Flat one, which has no row for those names, of none.
func (d *Desk) kinds(l *Line) (out []*Line) {
	of, texts := []*Line{l}, []string(nil)
	if l == &d.Line {
		return slices.DeleteFunc(d.shared.List(), func(k *Line) bool {
			return k.Name != "desk" || d.Flat
		})
	}
	if l.says() == "" {
		of = l.List()
	}
	for _, l := range of {
		text := l.says()
		if text != "" && !d.sentence(text) {
			text, _ = address(text)
		}
		texts = append(texts, text)
	}
	for _, k := range d.shared.List() {
		if k.fits == nil {
			k.fits = pattern(k.Name)
		}
		if slices.ContainsFunc(texts, k.fits) {
			out = append(out, k)
		}
	}
	return out
}

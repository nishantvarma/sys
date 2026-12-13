func (l *lensing) help(outline.Key) string {
	keys := view.Keys(l.made.tree.Kind)
	for _, b := range l.bindings() {
		keys = append(keys, [2]string{b.key, b.desc})
	}
	title := lenses[l.lens].name + " — keys"
	if l.t == nil {
		outline.Help(l.ui, title, keys)
	} else {
		tty.Help(l.t, title, keys)
	}
	l.drew = ""
	return ""
}

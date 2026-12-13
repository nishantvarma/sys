// row sets a diff's line as written, cut at the view's edge. It is not set
// text, so a click names the part whole (word).
func (t *setter) row(n *outline.Node, in int, fg string) {
	k := t.start(in).add(printable(n.Text), fg, "", false)
	t.out = append(t.out, line{ink: k.clip(t.w).pad(t.w, ""),
		spots: []spot{{x: 0, id: n.ID}}})
}

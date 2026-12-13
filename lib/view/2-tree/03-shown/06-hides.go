// hides is whether unfolded part n hides what showing it whole would show: a
// paragraph, or a leaf its row cuts short.
func (v *Term) hides(n *outline.Node) bool {
	w, _ := v.Size()
	cut := func(k *outline.Node) bool {
		return len(holds(k)) == 0 && len(v.leaf(k, w)) > 1
	}
	hide := func(k *outline.Node) bool {
		return k.Kind == "para" || cut(k)
	}
	return cut(n) || slices.ContainsFunc(holds(n), hide)
}

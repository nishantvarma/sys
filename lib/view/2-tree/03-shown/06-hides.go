// hides is whether unfolded part n hides what showing it whole would show: a
// paragraph, or a leaf its row cuts short (paint), as any other wraps.
func (v *Term) hides(n *tree.Node) bool {
	w, _ := v.Size()
	cut := func(k *tree.Node) bool {
		short := k.Kind == "code" || k.Kind == "table" ||
			k.Kind == "commit"
		return short && len(holds(k)) == 0 && len(v.leaf(k, w)) > 1
	}
	hide := func(k *tree.Node) bool {
		return k.Kind == "para" || cut(k)
	}
	return cut(n) || slices.ContainsFunc(holds(n), hide)
}

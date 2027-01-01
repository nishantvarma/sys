func (a *app) size(w, h int) {
	a.out.Encode(tree.Msg{Size: &tree.Size{W: w, H: h}})
}

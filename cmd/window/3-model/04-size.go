func (a *app) size(w, h int) {
	a.out.Encode(outline.Msg{Size: &outline.Size{W: w, H: h}})
}

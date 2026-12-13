// Wake has Key return as a resize does (tty's Wake).
func (v *Term) Wake() {
	if v.t != nil {
		v.t.Wake()
	}
}

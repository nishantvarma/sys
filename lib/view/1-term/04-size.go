// Size is how much the view shows at once.
func (v *Term) Size() (int, int) {
	if v.t == nil {
		return v.w, v.h
	}
	return v.t.Size()
}

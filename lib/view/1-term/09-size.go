// Size is how much the view shows at once.
func (v *Term) Size() (int, int) {
	if v.region {
		return v.w, v.h
	}
	return v.t.Size()
}

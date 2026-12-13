func (v taking) Key() (outline.Key, bool) {
	return take(v.View, v.keys, v.wt)
}

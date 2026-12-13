func (v *Term) isPicture() bool {
	return v.last != nil && v.last.Kind == "picture"
}

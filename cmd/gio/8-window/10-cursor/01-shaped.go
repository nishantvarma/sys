// shaped is how pane p's cursor looks now, c where keys go to p: hollow where
// they do not, and none in the dark half of a blink.
func (v *window) shaped(gtx layout.Context, p *pane, c shape,
	blinks bool) shape {
	switch {
	case !v.keys(p):
		return hollow
	case blinks && v.dark(gtx):
		return none
	}
	return c
}

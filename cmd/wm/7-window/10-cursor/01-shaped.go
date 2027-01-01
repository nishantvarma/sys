// shaped is how program p's cursor looks now, c where keys go to p: hollow
// where they do not, and none in the dark half of a blink.
func (v *window) shaped(p *program, c shape, blinks bool) shape {
	switch {
	case !v.keys(p):
		return hollow
	case blinks && v.dark():
		return none
	}
	return c
}

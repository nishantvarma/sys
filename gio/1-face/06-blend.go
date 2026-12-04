// blend lays ink to, covering a of 255, over what is there; a neighbour's ink
// may be, so it only ever goes further from the ground, from
func blend(have, to, from, a uint8) uint8 {
	if a == 0 {
		return have
	}
	v := uint8(int(have) + (int(to)-int(have))*int(a)/255)
	if to >= from {
		return max(have, v)
	}
	return min(have, v)
}

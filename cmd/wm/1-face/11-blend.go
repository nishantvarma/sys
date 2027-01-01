// blend lays ink to, at coverage a of 255, over have, one part of a pixel.
// have may hold a neighbour's ink already, so the result only moves further
// from the ground, from, and never back toward it.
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

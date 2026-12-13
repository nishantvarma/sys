// sixd is a step of the cube as a byte, st's sixd_to_16bit.
func sixd(x Color) uint8 {
	if x == 0 {
		return 0
	}
	return uint8(0x37 + 0x28*x)
}

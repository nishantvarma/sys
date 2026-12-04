// argb is a pixel as _NET_WM_ICON holds one, 0xAARRGGBB
func argb(c color.NRGBA) uint32 {
	return uint32(c.A)<<24 | uint32(c.R)<<16 | uint32(c.G)<<8 |
		uint32(c.B)
}

func hex(c string) color.NRGBA {
	n, _ := strconv.ParseUint(c[1:], 16, 32)
	return color.NRGBA{
		R: uint8(n >> 16),
		G: uint8(n >> 8),
		B: uint8(n),
		A: 255,
	}
}

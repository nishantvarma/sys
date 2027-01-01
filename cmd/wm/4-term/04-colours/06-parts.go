// parts is the red, green and blue of a colour #rrggbb, as code puts them.
func parts(c string) [3]uint8 {
	n, _ := strconv.ParseUint(c[1:], 16, 32)
	return [3]uint8{uint8(n >> 16), uint8(n >> 8), uint8(n)}
}

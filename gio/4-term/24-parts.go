// parts is a colour, #rrggbb, in its red, green and blue, as code
// names them the other way
func parts(c string) [3]uint8 {
	n, _ := strconv.ParseUint(c[1:], 16, 32)
	return [3]uint8{uint8(n >> 16), uint8(n >> 8), uint8(n)}
}

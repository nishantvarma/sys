// strtol is C's strtol in base 10, as st's csiparse calls it: the number
// p starts with, past blanks and a sign, and how many bytes it took,
// none when it starts with no digit. A number st's int cannot hold is -1,
// as st makes a long's overflow.
func strtol(p []byte) (int, int) {
	i := 0
	for i < len(p) && (p[i] == ' ' || p[i] >= '\t' && p[i] <= '\r') {
		i++
	}
	neg := false
	if i < len(p) && (p[i] == '+' || p[i] == '-') {
		neg = p[i] == '-'
		i++
	}
	start, v, over := i, 0, false
	for ; i < len(p) && p[i] >= '0' && p[i] <= '9'; i++ {
		v = v*10 + int(p[i]-'0')
		over = over || v > math.MaxInt32
	}
	switch {
	case i == start:
		return 0, 0
	case over:
		return -1, i
	case neg:
		return -v, i
	}
	return v, i
}

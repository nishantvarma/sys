// centred is where a line wide pixels across runs when centred in n pixels.
// Of no width, it is the middle itself.
func centred(n, wide int) (from, to int) {
	from = (n - wide) / 2
	return from, from + wide
}

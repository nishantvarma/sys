// Label is a key as a help says it: " " as space, and tty's INT as the
// chord, C-c, as the other chords are named.
func Label(key string) string {
	switch key {
	case " ":
		return "space"
	case KInt:
		return "C-c"
	}
	return key
}

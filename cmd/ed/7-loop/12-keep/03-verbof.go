// verbOf is the key that keys, one said, start with, past its count.
func verbOf(keys []tty.Key) string {
	for _, k := range keys {
		if t := k.Token(); len(t) != 1 || t < "0" || t > "9" {
			return t
		}
	}
	return "0"
}
